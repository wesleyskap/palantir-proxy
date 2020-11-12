package proxy

import (
	"net/http/httptest"
	"testing"
)

func TestIsWebSocketRequest(t *testing.T) {
	req := httptest.NewRequest("GET", "ws://example.com/ws", nil)
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")

	if !IsWebSocketRequest(req) {
		t.Fatal("expected request to be recognized as WebSocket upgrade")
	}

	plainReq := httptest.NewRequest("GET", "http://example.com/api", nil)
	if IsWebSocketRequest(plainReq) {
		t.Fatal("expected plain request NOT to be recognized as WebSocket")
	}
}
