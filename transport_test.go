package l7lb

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaptelmanovArtem/l7lb/internal/endpoints"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

var setNewPods = func(startI, endI int, reader *endpoints.MockEndpointsReaderer, servers []*httptest.Server) {
	endpointsSlice := []*endpoints.Endpoint{}
	for i := startI; i < endI; i++ {
		url, _ := url.Parse(servers[i].URL)

		endp := &endpoints.Endpoint{
			Address: url.Hostname(),
			Port:    url.Port(),
		}

		endpointsSlice = append(endpointsSlice, endp)
	}

	reader.Set(endpointsSlice)
}

var startNewServers = func(count int) ([]*httptest.Server, []atomic.Int64) {
	servers := make([]*httptest.Server, count)
	hits := make([]atomic.Int64, count)

	for i := range count {
		servers[i] = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "plain/text")
			w.WriteHeader(http.StatusOK)

			w.Write([]byte("Hello world"))
			hits[i].Add(1)
		}))
	}

	return servers, hits
}

var sendNRequest = func(url string, n int, client *http.Client, t *testing.T) {
	for range n {
		resp, err := client.Get(url)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		_, err = io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Failed to read response body: %v", err)
		}
		resp.Body.Close()
	}

}

func TestLbWorking(t *testing.T) {
	mockReader := &endpoints.MockEndpointsReaderer{}

	servers, hits := startNewServers(10)
	setNewPods(0, 10, mockReader, servers)

	defer func() {
		for _, server := range servers {
			server.Close()
		}
	}()

	l7transport, err := NewL7Transport(http.DefaultTransport, L7TransportConfig{
		Enabled: true,
		IncludedHosts: []string{
			servers[0].URL,
		},
		Reader:          mockReader,
		RefreshInterval: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("error occured, while creating trasport, %v", err)
	}

	client := &http.Client{
		Transport: l7transport,
	}

	sendNRequest(servers[0].URL, 1000, client, t)

	for i := range hits {
		if hits[i].Load() == 0 {
			t.Errorf("Server %d did not receive any requests, received: %d", i, hits[i].Load())
		}

		t.Logf("Hits, I = %d, H = %d", i, hits[i].Load())
	}
}

func TestLbDestinationChanged(t *testing.T) {
	mockReader := &endpoints.MockEndpointsReaderer{}

	servers, hits := startNewServers(4)
	setNewPods(0, 2, mockReader, servers)

	defer func() {
		for _, server := range servers {
			server.Close()
		}
	}()

	l7transport, _ := NewL7Transport(http.DefaultTransport, L7TransportConfig{
		Enabled: true,
		IncludedHosts: []string{
			servers[0].URL,
		},
		Reader:          mockReader,
		RefreshInterval: 50 * time.Millisecond,
	})
	client := &http.Client{
		Transport: l7transport,
	}

	sendNRequest(servers[0].URL, 1000, client, t)

	setNewPods(2, 4, mockReader, servers)
	expectedFirstBucket := 1000
	expectedSecondBucket := 1000

	func() {
		timeout := time.After(time.Second)

		for {
			select {
			case <-timeout:
				t.Fatalf("request to the new set of pods didn't happen, timeout 1s")
				return
			case <-time.After(5 * time.Millisecond):
				sendNRequest(servers[0].URL, 1, client, t)
				if hits[2].Load() == 0 && hits[3].Load() == 0 {
					expectedFirstBucket++
				} else {
					return
				}
			}
		}
	}()

	sendNRequest(servers[0].URL, expectedSecondBucket-1, client, t)

	actualFirstBucket := hits[0].Load() + hits[1].Load()
	if actualFirstBucket != int64(expectedFirstBucket) {
		t.Errorf("expected %d sum for 0 and 1 server, actual was %d", expectedFirstBucket, actualFirstBucket)
	}

	actualSecondBucket := hits[2].Load() + hits[3].Load()
	if actualSecondBucket != int64(1000) {
		t.Errorf("expected %d sum for 2 and 3 server, actual was %d", 1000, actualSecondBucket)
	}
}

func TestK8sProviderGetEndpoints(t *testing.T) {
	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		panic(err.Error())
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		t.Fatal(err)
	}

	provider, err := endpoints.NewK8sEndpointsProvider(clientset)
	result, err := provider.Endpoints(context.Background(), "http://echo-service.l7lb.svc.cluster.local")
	if err != nil {
		t.Fatal(err)
	}

	jsonB, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(string(jsonB))
}

func TestL7RoundTripDoesntChangeRequestExceptHost(t *testing.T) {
	//var got *http.Request

	// l7transport, _ := NewL7Transport(http.DefaultTransport, L7TransportConfig{
	// 	Enabled: true,
	// 	IncludedHosts: []string{
	// 		"http://service-1.services.svc.local",
	// 		"http://service-1.services.svc.local:80",
	// 		"http://service-2.services.svc.local:80",
	// 		"http://service-2.services.svc.local:80",
	// 		"http://service-3.services.svc.local:80",
	// 		"http://service-3.services.svc.local:80",
	// 	},
	// 	Reader: &endpoints.MockEndpointsReaderer{},
	// })
	// client := &http.Client{
	// 	Transport: l7transport,
	// }

	// if client != nil {
	// 	time.Sleep(1000 * time.Second)
	// }

	// req, err := http.NewRequest(http.MethodGet, "http://echo/hello/world?test=1", nil)
	// if err != nil {
	// 	t.Fatal(err)
	// }
	// res, err := client.Do(req)
	// if err != nil {
	// 	t.Fatalf("Error, sending request %v", err)
	// }

	// defer res.Body.Close()

	// _, err = io.ReadAll(res.Body)
	// if err != nil {
	// 	t.Fatalf("Failed to read response body: %v", err)
	// }

	// if got.URL.Path != "/hello/world" {
	// 	t.Errorf("path = %q, want %q", got.URL.Path, "/hello/world")
	// }

	// if got.Host != "echo" {
	// 	t.Errorf("Host = %q, want %q", got.Host, "echo")
	// }

	// if got.URL.RawQuery != "test=1" {
	// 	t.Errorf("RawQuery = %q, want %q", got.URL.RawQuery, "test=1")
	// }

	// if req.URL.Host != "echo" {
	// 	t.Errorf("caller's URL host changed to %q", req.URL.Host)
	// }
}
