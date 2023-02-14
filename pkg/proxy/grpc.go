package proxy

import (
	"net/http"
	"strings"
)

// IsGRPCRequest inspects request headers for gRPC content type.
func IsGRPCRequest(req *http.Request) bool {
	ct := req.Header.Get("Content-Type")
	return strings.HasPrefix(ct, "application/grpc")
}

// PrepareGRPCHeader injects gRPC proxying headers and returns h2c transport parameters.
func PrepareGRPCHeader(req *http.Request) {
	req.Header.Set("X-Forwarded-Proto", "grpc")
	req.Header.Set("TE", "trailers")
}
