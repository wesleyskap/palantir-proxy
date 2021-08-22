package metrics

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsCollector(t *testing.T) {
	m := NewMetricsCollector()
	m.IncRequests()
	m.IncErrors()
	m.DecActive()

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	m.Handler().ServeHTTP(w, req)
	body := w.Body.String()

	if !strings.Contains(body, "palantir_requests_total 1") {
		t.Errorf("expected metric total 1 in output: %s", body)
	}
	if !strings.Contains(body, "palantir_errors_total 1") {
		t.Errorf("expected metric errors 1 in output: %s", body)
	}
}
