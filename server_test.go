package devd

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	rice "github.com/GeertJohan/go.rice"
	"github.com/cortesi/devd/inject"
	"github.com/cortesi/devd/ricetemp"
	"github.com/cortesi/termlog"
)

var formatURLTests = []struct {
	tls    bool
	addr   string
	port   int
	output string
}{
	{true, "127.0.0.1", 8000, "https://localhost:8000"},
	{false, "127.0.0.1", 8000, "http://localhost:8000"},
	{false, "127.0.0.1", 80, "http://localhost"},
	{true, "127.0.0.1", 443, "https://localhost"},
	{false, "127.0.0.1", 443, "http://localhost:443"},
}

func TestFormatURL(t *testing.T) {
	for i, tt := range formatURLTests {
		url := formatURL(tt.tls, tt.addr, tt.port)
		if url != tt.output {
			t.Errorf("Test %d, expected \"%s\" got \"%s\"", i, tt.output, url)
		}
	}
}

func TestPickPort(t *testing.T) {
	_, err := pickPort("127.0.0.1", 8000, 10000, true)
	if err != nil {
		t.Errorf("Could not bind to any port: %s", err)
	}
	_, err = pickPort("127.0.0.1", 8000, 8000, true)
	if err == nil {
		t.Errorf("Expected not to be able to bind to any port")
	}

}

func fsEndpoint(s string) *filesystemEndpoint {
	e, _ := newFilesystemEndpoint(s, []string{})
	return e
}

func TestDevdRouteHandler(t *testing.T) {
	logger := termlog.NewLog()
	logger.Quiet()
	r := Route{"", "/", fsEndpoint("./testdata")}
	templates := ricetemp.MustMakeTemplates(rice.MustFindBox("templates"))
	ci := inject.CopyInject{}

	devd := Devd{LivereloadRoutes: true}
	h := devd.WrapHandler(logger, r.Endpoint.Handler("", templates, ci))
	ht := handlerTester{t, h}

	AssertCode(t, ht.Request("GET", "/", nil), 200)
}

func TestDevdHandler(t *testing.T) {
	logger := termlog.NewLog()
	logger.Quiet()
	templates := ricetemp.MustMakeTemplates(rice.MustFindBox("templates"))

	devd := Devd{LivereloadRoutes: true, WatchPaths: []string{"./"}}
	err := devd.AddRoutes([]string{"./"}, []string{})
	if err != nil {
		t.Error(err)
	}
	h, err := devd.Router(logger, templates)
	if err != nil {
		t.Error(err)
	}
	ht := handlerTester{t, h}

	AssertCode(t, ht.Request("GET", "/", nil), 200)
	AssertCode(t, ht.Request("GET", "/nonexistent", nil), 404)
}

func TestDevdSPA(t *testing.T) {
	const index = "<!doctype html><title>SPA</title>"
	const script = "console.log('asset')"
	const override = "<!doctype html><title>Custom fallback</title>"
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{
		"index.html":       index,
		"assets/script.js": script,
		"fallback.html":    override,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}

	logger := termlog.NewLog()
	logger.Quiet()
	templates := ricetemp.MustMakeTemplates(rice.MustFindBox("templates"))
	dd := Devd{SPA: true}
	routes := []string{"/app/=" + root, "/empty/=" + t.TempDir()}
	if err := dd.AddRoutes(routes, []string{"/app/custom/=/fallback.html"}); err != nil {
		t.Fatal(err)
	}
	h, err := dd.Router(logger, templates)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		method, path string
		status       int
		body         string
		location     string
	}{
		{http.MethodGet, "/app/settings/profile?tab=account", http.StatusOK, index, ""},
		{http.MethodGet, "/app/settings/index.html", http.StatusOK, index, ""},
		{http.MethodGet, "/app/missing.js", http.StatusOK, index, ""},
		{http.MethodHead, "/app/settings/profile", http.StatusOK, "", ""},
		{http.MethodGet, "/app/assets/script.js", http.StatusOK, script, ""},
		{http.MethodGet, "/app/assets/", http.StatusOK, "script.js", ""},
		{http.MethodGet, "/app/index.html", http.StatusMovedPermanently, "", "./"},
		{http.MethodGet, "/app/custom/profile", http.StatusOK, override, ""},
		{http.MethodGet, "/app/custom/missing.js", http.StatusOK, index, ""},
		{http.MethodPost, "/app/settings/profile", http.StatusNotFound, "", ""},
		{http.MethodGet, "/empty/settings/profile", http.StatusNotFound, "", ""},
		{http.MethodGet, "/outside", http.StatusNotFound, "", ""},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			ht := handlerTester{t, h}
			resp := ht.Request(tt.method, tt.path, nil)
			AssertCode(t, resp, tt.status)
			if tt.body != "" && !strings.Contains(resp.Body.String(), tt.body) {
				t.Errorf("response body does not contain %q", tt.body)
			}
			if tt.method == http.MethodHead && resp.Body.Len() != 0 {
				t.Error("HEAD response has a body")
			}
			if got := resp.Header().Get("Location"); got != tt.location {
				t.Errorf("Location = %q, want %q", got, tt.location)
			}
			if tt.body == index && !strings.HasPrefix(resp.Header().Get("Content-Type"), "text/html") {
				t.Errorf("SPA response has Content-Type %q", resp.Header().Get("Content-Type"))
			}
		})
	}

	dd.SPA = false
	h, err = dd.Router(logger, templates)
	if err != nil {
		t.Fatal(err)
	}
	ht := handlerTester{t, h}
	AssertCode(t, ht.Request(http.MethodGet, "/app/settings/profile", nil), http.StatusNotFound)
}

func TestGetTLSConfig(t *testing.T) {
	_, err := getTLSConfig("nonexistent")
	if err == nil {
		t.Error("Expected failure, found success.")
	}
	_, err = getTLSConfig("./testdata/certbundle.pem")
	if err != nil {
		t.Errorf("Could not get TLS config: %s", err)
	}
}

var credentialsTests = []struct {
	spec  string
	creds *Credentials
}{
	{"foo:bar", &Credentials{"foo", "bar"}},
	{"foo:", nil},
	{":bar", nil},
	{"foo:bar:voing", &Credentials{"foo", "bar:voing"}},
	{"foo", nil},
}

func TestCredentials(t *testing.T) {
	for i, data := range credentialsTests {
		got, _ := CredentialsFromSpec(data.spec)
		if !reflect.DeepEqual(data.creds, got) {
			t.Errorf("%d: got %v, expected %v", i, got, data.creds)
		}
	}
}
