package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/wesleyskap/palantir-proxy/pkg/api"
	"github.com/wesleyskap/palantir-proxy/pkg/logging"
	"github.com/wesleyskap/palantir-proxy/pkg/metrics"
	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

func main() {
	r := router.NewRouter()
	logger := logging.NewLogger(os.Stdout)
	metricsColl := metrics.NewMetricsCollector()
	apiServer := api.NewServer(r)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/routes", apiServer.RoutesHandler)
	mux.Handle("/metrics", metricsColl.Handler())
	mux.HandleFunc("/dashboard/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, "<html><body><h1>Palantir Proxy Dashboard</h1><p>Running on Go 1.14+</p></body></html>")
	})

	logger.LogRequest(logging.LogEntry{
		Level:   "INFO",
		Message: "Palantir Proxy initialized successfully on port 8080",
	})

	http.ListenAndServe(":8080", mux)
}
