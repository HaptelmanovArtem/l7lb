package main

import (
	"io"
	"net/http"
	"os"
	"time"

	"github.com/HaptelmanovArtem/l7lb"
	"github.com/HaptelmanovArtem/l7lb/internal/endpoints"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

const defaultPort = ":8080"
const destAddress = "http://echo-service.l7lb.svc.cluster.local"

var httpClient *http.Client

func main() {
	config, err := rest.InClusterConfig()
	if err != nil {
		panic(err.Error())
	}

	clientSet, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	k8sProvider, err := endpoints.NewK8sEndpointsProvider(clientSet)
	if err != nil {
		panic(err.Error())
	}

	includedHost := os.Getenv("INCLUDE_HOST")

	l7transport, _ := l7lb.NewL7Transport(http.DefaultTransport, l7lb.L7TransportConfig{
		Enabled: os.Getenv("ENABLED") == "True",
		IncludedHosts: []string{
			includedHost,
		},
		Reader:          k8sProvider,
		RefreshInterval: 150 * time.Millisecond,
	})
	httpClient = &http.Client{
		Transport: l7transport,
	}

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		res, err := httpClient.Get(destAddress + "/test")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("content-type", "plain/text")
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	http.ListenAndServe(defaultPort, nil)
}
