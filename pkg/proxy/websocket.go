package proxy

import (
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
)

var (
	// ErrHijackNotSupported is returned when the underlying ResponseWriter does not support Hijacker interface.
	ErrHijackNotSupported = errors.New("websocket: response writer does not implement http.Hijacker")
)

// IsWebSocketRequest returns true if incoming HTTP headers request a WebSocket upgrade.
func IsWebSocketRequest(req *http.Request) bool {
	containsHeader := func(header string, value string) bool {
		for _, v := range req.Header[header] {
			if strings.EqualFold(v, value) {
				return true
			}
		}
		return false
	}
	return containsHeader("Connection", "upgrade") && containsHeader("Upgrade", "websocket")
}

// ProxyWebSocket hijacks client connection and proxies bidirectional raw TCP stream to backend.
func ProxyWebSocket(w http.ResponseWriter, req *http.Request, targetAddr string) error {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return ErrHijackNotSupported
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		return err
	}
	defer clientConn.Close()

	backendConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		return err
	}
	defer backendConn.Close()

	if err := req.Write(backendConn); err != nil {
		return err
	}

	errCh := make(chan error, 2)
	go func() {
		_, err := io.Copy(backendConn, clientConn)
		errCh <- err
	}()
	go func() {
		_, err := io.Copy(clientConn, backendConn)
		errCh <- err
	}()

	<-errCh
	return nil
}
