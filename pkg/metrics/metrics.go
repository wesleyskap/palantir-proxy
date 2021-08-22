package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

// MetricsCollector tracks request stats and formats output for Prometheus.
// Struct fields ordered largest to smallest byte size for memory alignment.
type MetricsCollector struct {
	totalRequests  uint64
	errorCount     uint64
	activeRequests int64
}

// NewMetricsCollector creates a MetricsCollector instance.
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{}
}

// IncRequests increments total requests and active requests gauge.
func (m *MetricsCollector) IncRequests() {
	atomic.AddUint64(&m.totalRequests, 1)
	atomic.AddInt64(&m.activeRequests, 1)
}

// DecActive decrements active requests gauge.
func (m *MetricsCollector) DecActive() {
	atomic.AddInt64(&m.activeRequests, -1)
}

// IncErrors increments error counter.
func (m *MetricsCollector) IncErrors() {
	atomic.AddUint64(&m.errorCount, 1)
}

// Handler returns Prometheus text format endpoint handler.
func (m *MetricsCollector) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		total := atomic.LoadUint64(&m.totalRequests)
		active := atomic.LoadInt64(&m.activeRequests)
		errs := atomic.LoadUint64(&m.errorCount)

		fmt.Fprintf(w, "# HELP palantir_requests_total Total HTTP requests processed\n")
		fmt.Fprintf(w, "# TYPE palantir_requests_total counter\n")
		fmt.Fprintf(w, "palantir_requests_total %d\n\n", total)

		fmt.Fprintf(w, "# HELP palantir_active_requests Currently active requests\n")
		fmt.Fprintf(w, "# TYPE palantir_active_requests gauge\n")
		fmt.Fprintf(w, "palantir_active_requests %d\n\n", active)

		fmt.Fprintf(w, "# HELP palantir_errors_total Total backend proxy errors\n")
		fmt.Fprintf(w, "# TYPE palantir_errors_total counter\n")
		fmt.Fprintf(w, "palantir_errors_total %d\n", errs)
	})
}
