package main

import (
	"flag"
	"fmt"
	"gc-analyzer/metrics"
	"net/http"
)

func main() {
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	c := metrics.NewCollector()

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", c.MetricsHandler)
	mux.HandleFunc("/", c.TextHandler)
	mux.HandleFunc("/gc/percent", c.SetGCPercentHandler)
	mux.HandleFunc("/gc/now", c.RunGCNowHandler)

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("GC Analyzer listening on http://localhost%s\n", addr)
	fmt.Printf("Endpoints:\n")
	fmt.Printf("  GET  /            - human-readable stats\n")
	fmt.Printf("  GET  /metrics     - Prometheus metrics\n")
	fmt.Printf("  POST /gc/now      - trigger GC\n")
	fmt.Printf("  POST /gc/percent?value=50  - set GC percent\n")

	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
}
