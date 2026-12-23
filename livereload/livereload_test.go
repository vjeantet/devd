package livereload

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cortesi/termlog"
)

func TestServeScript(t *testing.T) {
	want, err := os.ReadFile("static/client.js")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, ScriptPath, nil)
	server := Server{logger: termlog.NewLog()}
	server.ServeScript(recorder, request)

	if len(want) == 0 || !bytes.Equal(recorder.Body.Bytes(), want) {
		t.Error("response does not contain the embedded LiveReload client")
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/javascript" {
		t.Errorf("content type = %q, want application/javascript", got)
	}
}
