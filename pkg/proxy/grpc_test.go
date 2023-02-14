package proxy

import (
	"net/http/httptest"
	"testing"
)

func TestIsGRPCRequest(t *testing.T) {
	req := httptest.NewRequest("POST", "/service.UserService/GetUser", nil)
	req.Header.Set("Content-Type", "application/grpc")

	if !IsGRPCRequest(req) {
		t.Fatal("expected request to be identified as gRPC stream")
	}

	PrepareGRPCHeader(req)
	if req.Header.Get("TE") != "trailers" {
		t.Fatalf("expected TE: trailers header for gRPC proxying")
	}
}
