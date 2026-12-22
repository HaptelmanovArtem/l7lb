package l7lb

import (
	"errors"
	"net/http"
	"net/url"
)

const supportedSchema = "http"

var (
	errUnsupportedSchema = errors.New("unsupported schema provided")
	errEmptyHostList     = errors.New("empty host list not allowed")
)

var portMap = map[string]string{
	"http": "80",
}

type L7Transport struct {
	next     http.RoundTripper
	connKeys []l7ConnKey
	storage  *l7TargetStorage
}

func NewL7Transport(next http.RoundTripper, cfg L7TransportConfig) (*L7Transport, error) {
	if next == nil {
		next = http.DefaultTransport
	}

	var connKeys []l7ConnKey
	hostsCount := len(cfg.IncludedHosts)
	storage := &l7TargetStorage{
		data: map[l7ConnKey]l7TargetState{},
	}

	if hostsCount > 0 {
		connKeys = make([]l7ConnKey, hostsCount)
		for i, host := range cfg.IncludedHosts {
			url, err := url.Parse(host)
			if err != nil {
				return nil, err
			}

			if url.Scheme != supportedSchema {
				return nil, errUnsupportedSchema
			}

			ck := buildL7ConnectionKey(url)
			connKeys[i] = ck
			storage.add(ck)
		}
	}

	return &L7Transport{
		next:     next,
		connKeys: connKeys,
		storage:  storage,
	}, nil
}

func (t *L7Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != supportedSchema || len(t.connKeys) == 0 {
		return t.next.RoundTrip(req)
	}

	target := buildL7ConnectionKey(req.URL)

	found := false
	for _, ck := range t.connKeys {
		if ck.addr == target.addr && ck.port == target.port {
			found = true
			break
		}
	}

	if !found {
		return t.next.RoundTrip(req)
	}

	// TODO: need to find correct addr here
	newReq := req.Clone(req.Context())

	return t.next.RoundTrip(newReq)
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
