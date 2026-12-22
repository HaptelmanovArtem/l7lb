package l7lb

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/HaptelmanovArtem/l7lb/internal/endpoints"
)

const supportedSchema = "http"

var (
	errUnsupportedSchema      = errors.New("unsupported schema provided")
	errReaderRequired         = errors.New("endpoints reader is required")
	errInvalidRefreshInterval = errors.New("refresh interval must be more than 0")
)

var portMap = map[string]string{
	"http": "80",
}

type L7Transport struct {
	next     http.RoundTripper
	connKeys []l7ConnKey
	storage  *l7TargetStorage
	Cancel   context.CancelFunc
}

func NewL7Transport(next http.RoundTripper, cfg L7TransportConfig) (*L7Transport, error) {
	if next == nil {
		next = http.DefaultTransport
	}

	if cfg.Reader == nil {
		return nil, errReaderRequired
	}

	if cfg.RefreshInterval <= 0 {
		return nil, errInvalidRefreshInterval
	}

	ctx, cancel := context.WithCancel(context.Background())

	connKeysHash := map[l7ConnKey]struct{}{}
	var connKeys []l7ConnKey

	storage := &l7TargetStorage{
		data: map[l7ConnKey][]*l7Target{},
	}

	connKeys = []l7ConnKey{}
	for _, host := range cfg.IncludedHosts {
		url, err := url.Parse(host)
		if err != nil {
			cancel()
			return nil, err
		}

		if url.Scheme != supportedSchema {
			cancel()
			return nil, errUnsupportedSchema
		}

		ck := buildL7ConnectionKey(url)
		_, exist := connKeysHash[ck]
		if exist {
			continue
		} else {
			connKeysHash[ck] = struct{}{}
		}

		connKeys = append(connKeys, ck)
		storage.add(ck)

		go doUpdator(ctx, host, ck, cfg.Reader, storage, cfg.RefreshInterval)
	}

	return &L7Transport{
		next:     next,
		connKeys: connKeys,
		storage:  storage,
		Cancel:   cancel,
	}, nil
}

func doUpdator(ctx context.Context, service string, ck l7ConnKey, reader endpoints.EndpointsReaderer, storage *l7TargetStorage, interval time.Duration) {
	res, err := reader.Endpoints(ctx, service)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		storage.setTargets(ck, res)
	}

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Updator was cancelled")
			return
		case <-time.After(interval):
			res, err := reader.Endpoints(ctx, service)
			if err != nil {
				fmt.Println(err.Error())
			} else {
				//fmt.Printf("storage was updated for Service: %s \n", service)
				storage.setTargets(ck, res)
			}
		}
	}
}

func (t *L7Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != supportedSchema || len(t.connKeys) == 0 {
		return t.next.RoundTrip(req)
	}

	targetCk := buildL7ConnectionKey(req.URL)

	found := false
	for _, ck := range t.connKeys {
		if ck.addr == targetCk.addr && ck.port == targetCk.port {
			found = true
			break
		}
	}

	if !found {
		return t.next.RoundTrip(req)
	}

	newTarget := selectTargetHost(t, targetCk)
	if newTarget == "" {
		return t.next.RoundTrip(req)
	}

	newReq := req.Clone(req.Context())
	newReq.URL.Host = newTarget

	return t.next.RoundTrip(newReq)
}

func selectTargetHost(t *L7Transport, ck l7ConnKey) string {
	t.storage.rw.RLock()
	defer t.storage.rw.RUnlock()

	data := t.storage.data[ck]

	if len(data) == 0 {
		return ""
	}

	one := data[rand.Intn(len(data))]
	two := data[rand.Intn(len(data))]

	if one.used.Load() > two.used.Load() {
		two.used.Add(1)
		return net.JoinHostPort(two.addr, two.port)
	}

	one.used.Add(1)
	return net.JoinHostPort(one.addr, one.port)
}

func buildL7ConnectionKey(url *url.URL) l7ConnKey {
	port := url.Port()
	if port == "" {
		port = portMap[url.Scheme]
	}

	return l7ConnKey{
		addr: url.Hostname(),
		port: port,
	}
}
