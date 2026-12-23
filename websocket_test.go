package devd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cortesi/termlog"
	"github.com/gorilla/websocket"
)

func TestDevdWebSocketProxy(t *testing.T) {
	const protocol = "vite-hmr"
	upgrader := websocket.Upgrader{Subprotocols: []string{protocol}}
	backend := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.RequestURI(), "/backend/hmr%2Froom?from=backend&session=123"; got != want {
			t.Errorf("backend URI = %q, want %q", got, want)
		}
		if got := r.Header.Get("X-Forwarded-Proto"); got != "https" {
			t.Errorf("X-Forwarded-Proto = %q, want https", got)
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade backend: %v", err)
			return
		}
		defer conn.Close()
		deadline := time.Now().Add(5 * time.Second)
		conn.SetReadDeadline(deadline)
		conn.SetWriteDeadline(deadline)

		if err := conn.WriteMessage(websocket.TextMessage, []byte("ready")); err != nil {
			t.Errorf("write backend greeting: %v", err)
			return
		}
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("read backend message: %v", err)
			return
		}
		if err := conn.WriteMessage(messageType, message); err != nil {
			t.Errorf("echo backend message: %v", err)
		}
	}))
	defer backend.Close()

	dd := Devd{ServingScheme: "https", Livereload: true}
	if err := dd.AddRoutes([]string{"/app/=" + backend.URL + "/backend?from=backend"}, nil); err != nil {
		t.Fatal(err)
	}
	logger := termlog.NewLog()
	logger.Quiet()
	handler, err := dd.Router(logger, nil)
	if err != nil {
		t.Fatal(err)
	}
	frontend := httptest.NewTLSServer(handler)
	defer frontend.Close()

	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
		Subprotocols:     []string{protocol},
		TLSClientConfig:  frontend.Client().Transport.(*http.Transport).TLSClientConfig,
	}
	target := "wss" + strings.TrimPrefix(frontend.URL, "https") + "/app/hmr%2Froom?session=123"
	conn, _, err := dialer.DialContext(t.Context(), target, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if got := conn.Subprotocol(); got != protocol {
		t.Errorf("subprotocol = %q, want %s", got, protocol)
	}

	deadline := time.Now().Add(5 * time.Second)
	conn.SetReadDeadline(deadline)
	conn.SetWriteDeadline(deadline)
	if messageType, message, err := conn.ReadMessage(); err != nil || messageType != websocket.TextMessage || string(message) != "ready" {
		t.Fatalf("read greeting = (%d, %q, %v), want a ready text message", messageType, message, err)
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, []byte("ping")); err != nil {
		t.Fatal(err)
	}
	if messageType, message, err := conn.ReadMessage(); err != nil || messageType != websocket.BinaryMessage || string(message) != "ping" {
		t.Fatalf("read echo = (%d, %q, %v), want a ping binary message", messageType, message, err)
	}
}
