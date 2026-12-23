package fileserver

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"testing/fstest"
	"time"

	"github.com/cortesi/devd/inject"
	"github.com/cortesi/devd/routespec"
)

func TestFileServerByteRanges(t *testing.T) {
	const body = "0123456789"
	const etag = `"current"`
	modtime := time.Unix(1_700_000_000, 0).UTC()
	fs := &FileServer{
		Root: http.FS(fstest.MapFS{"page.html": {Data: []byte(body), ModTime: modtime}}),
		// Configure sniffing without a match to exercise rewinding before ServeContent.
		Inject: inject.CopyInject{
			ContentType: "text/html",
			Within:      64,
			Marker:      regexp.MustCompile(`</body>`),
			Payload:     []byte("<script></script>"),
		},
	}

	for _, tt := range []struct {
		name, method, byteRange string
		validators              map[string]string
		status                  int
		contentRange, length    string
		body                    string
	}{
		{name: "partial", method: http.MethodGet, byteRange: "bytes=2-4", status: 206, contentRange: "bytes 2-4/10", length: "3", body: "234"},
		{name: "suffix", method: http.MethodGet, byteRange: "bytes=-2", status: 206, contentRange: "bytes 8-9/10", length: "2", body: "89"},
		{name: "unsatisfiable", method: http.MethodGet, byteRange: "bytes=15-", status: 416, contentRange: "bytes */10"},
		{name: "HEAD ignores Range", method: http.MethodHead, byteRange: "bytes=2-4", status: 200, length: "10"},
		{name: "If-Range match", method: http.MethodGet, byteRange: "bytes=2-4", validators: map[string]string{"If-Range": etag}, status: 206, contentRange: "bytes 2-4/10", length: "3", body: "234"},
		{name: "If-Range mismatch", method: http.MethodGet, byteRange: "bytes=2-4", validators: map[string]string{"If-Range": `"stale"`}, status: 200, length: "10", body: body},
		{
			name: "If-None-Match takes precedence", method: http.MethodGet, byteRange: "bytes=2-4",
			validators: map[string]string{"If-None-Match": `"stale"`, "If-Modified-Since": modtime.Format(http.TimeFormat)},
			status:     206, contentRange: "bytes 2-4/10", length: "3", body: "234",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/page.html", nil)
			req.Header.Set("Range", tt.byteRange)
			for name, value := range tt.validators {
				req.Header.Set(name, value)
			}
			resp := httptest.NewRecorder()
			resp.Header().Set("ETag", etag)
			fs.ServeHTTP(resp, req)

			if resp.Code != tt.status || resp.Header().Get("Content-Range") != tt.contentRange {
				t.Fatalf("got status %d and Content-Range %q, want %d and %q", resp.Code, resp.Header().Get("Content-Range"), tt.status, tt.contentRange)
			}
			if tt.status != http.StatusRequestedRangeNotSatisfiable {
				if resp.Header().Get("Accept-Ranges") != "bytes" || resp.Header().Get("Content-Length") != tt.length || resp.Body.String() != tt.body {
					t.Fatalf("response headers %v, body %q, want byte ranges, length %s, and body %q", resp.Header(), resp.Body, tt.length, tt.body)
				}
			}
		})
	}
}

func TestFileServerCompleteRangeResponses(t *testing.T) {
	fs := &FileServer{
		Root: http.FS(fstest.MapFS{
			"injected.html": {Data: []byte("<body>hello</body>")},
			"index.html":    {Data: []byte("application shell")},
			"fallback.html": {Data: []byte("notfound override")},
		}),
		Inject: inject.CopyInject{
			ContentType: "text/html",
			Within:      64,
			Marker:      regexp.MustCompile(`</body>`),
			Payload:     []byte("<script></script>"),
		},
		NotFoundRoutes: []routespec.RouteSpec{{Path: "/override/", Value: "/fallback.html"}},
	}
	for _, tt := range []struct {
		name, path, body string
	}{
		{name: "with injection", path: "/injected.html", body: "<body>hello<script></script></body>"},
		{name: "SPA fallback", path: "/missing", body: "application shell"},
		{name: "notfound override", path: "/override/missing.html", body: "notfound override"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Range", "bytes=0-4")
			resp := httptest.NewRecorder()
			fs.ServeSPAHTTPContext(req.Context(), resp, req)

			if resp.Code != http.StatusOK || resp.Header().Get("Content-Range") != "" || resp.Header().Get("Accept-Ranges") != "" || resp.Body.String() != tt.body {
				t.Fatalf("got status %d, headers %v, body %q, want complete body %q", resp.Code, resp.Header(), resp.Body, tt.body)
			}
		})
	}
}
