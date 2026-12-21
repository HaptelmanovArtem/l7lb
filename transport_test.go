package l7lb

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestL7RoundTrip(t *testing.T) {
	servers := make([]*httptest.Server, 3)
	hits := make([]atomic.Int64, 3)

	for i := range 3 {
		servers[i] = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "plain/text")
			w.WriteHeader(http.StatusOK)

			w.Write([]byte("Hello world"))
			hits[i].Add(1)
		}))
	}

	defer func() {
		for _, server := range servers {
			server.Close()
		}
	}()

	hosts := make([]string, 3)
	for i, server := range servers {
		host, _ := strings.CutPrefix(server.URL, "http://")

		hosts[i] = host
	}

	l7transport, _ := NewL7Transport(hosts, http.DefaultTransport, L7TransportConfig{
		Enabled: true,
	})
	client := &http.Client{
		Transport: l7transport,
	}

	for range 300 {
		resp, err := client.Get("http://echo")
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		_, err = io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Failed to read response body: %v", err)
		}
		resp.Body.Close()
	}

	for i := range hits {
		if hits[i].Load() == 0 {
			t.Errorf("Server %d did not receive any requests, received: %d", i, hits[i].Load())
		}

		t.Logf("Hits, I = %d, H = %d", i, hits[i].Load())
	}
}

func TestL7RoundTripConstructor(t *testing.T) {
	_, err := NewL7Transport([]string{}, http.DefaultTransport, L7TransportConfig{
		Enabled: true,
	})
	if err == nil {
		t.Fatalf("Can't create L7 transport with empty hosts")
	}

	_, err = NewL7Transport(nil, http.DefaultTransport, L7TransportConfig{
		Enabled: true,
	})
	if err == nil {
		t.Fatalf("Can't create L7 transport with nil hosts")
	}

	_, err = NewL7Transport([]string{"http://test"}, nil, L7TransportConfig{
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("L7 should be created with nil next roundtripper")
	}
}

func TestL7RoundTripDoesntChangeRequestExceptHost(t *testing.T) {
	var got *http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		got = r.Clone(context.Background())

		w.Header().Set("content-type", "plain/text")
		w.WriteHeader(http.StatusOK)

		w.Write([]byte("Hello world"))
	}))

	serverHost, _ := strings.CutPrefix(server.URL, "http://")

	l7transport, _ := NewL7Transport([]string{serverHost}, http.DefaultTransport, L7TransportConfig{
		Enabled: true,
	})
	client := &http.Client{
		Transport: l7transport,
	}

	req, err := http.NewRequest(http.MethodGet, "http://echo/hello/world?test=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Error, sending request %v", err)
	}

	defer res.Body.Close()

	_, err = io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	if got.URL.Path != "/hello/world" {
		t.Errorf("path = %q, want %q", got.URL.Path, "/hello/world")
	}

	if got.Host != "echo" {
		t.Errorf("Host = %q, want %q", got.Host, "echo")
	}

	if got.URL.RawQuery != "test=1" {
		t.Errorf("RawQuery = %q, want %q", got.URL.RawQuery, "test=1")
	}

	if req.URL.Host != "echo" {
		t.Errorf("caller's URL host changed to %q", req.URL.Host)
	}
}
