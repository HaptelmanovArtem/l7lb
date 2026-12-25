// Test server that replaces traefik/whoami. It answers with the pod name and
// counts its own requests, so Prometheus can show how many each pod really got.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

func main() {
	hostname, err := os.Hostname() // in Kubernetes this is the pod name
	if err != nil {
		log.Fatal(err)
	}

	var requests atomic.Uint64

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "Hostname: %s\nRemoteAddr: %s\n%s %s %s\nHost: %s\n",
			hostname, r.RemoteAddr, r.Method, r.URL.RequestURI(), r.Proto, r.Host)
	})

	// Prometheus reads plain text, so one counter doesn't need a library.
	// Calls to /metrics aren't counted as requests.
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP echo_requests_total Requests handled by this pod.\n"+
			"# TYPE echo_requests_total counter\n"+
			"echo_requests_total %d\n", requests.Load())
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
