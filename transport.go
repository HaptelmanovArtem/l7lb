package l7lb

import (
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"sync/atomic"
)

type L7Transport struct {
	hosts  []string
	usage  []atomic.Uint64
	next   http.RoundTripper
	config l7TransportConfigInternal
}

func NewL7Transport(hosts []string, next http.RoundTripper, cfg L7TransportConfig) (*L7Transport, error) {
	if next == nil {
		next = http.DefaultTransport
	}

	if len(hosts) == 0 {
		return nil, fmt.Errorf("Empty host list detected")
	}

	hostsCount := len(cfg.IncludedHosts)
	var addresses []*l7TargetAddress

	if hostsCount > 0 {
		addresses = make([]*l7TargetAddress, hostsCount)

		for i, host := range cfg.IncludedHosts {
			url, err := url.Parse(host)
			if err != nil {
				panic(err)
			}

			addresses[i] = buildL7TargetAddress(url)
		}
	}

	internalCfg := l7TransportConfigInternal{
		enabled:   cfg.Enabled,
		addresses: addresses,
	}

	return &L7Transport{
		hosts:  hosts,
		next:   next,
		usage:  make([]atomic.Uint64, len(hosts)),
		config: internalCfg,
	}, nil
}

func (t *L7Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !t.config.enabled {
		return t.next.RoundTrip(req)
	}

	target := buildL7TargetAddress(req.URL)
	found := false
	for _, addr := range t.config.addresses {
		found = addr.addr == target.addr && addr.schema == target.schema
	}

	if !found {
		return t.next.RoundTrip(req)
	}

	one := rand.Intn(len(t.hosts))
	two := rand.Intn(len(t.hosts))

	oneUsage := t.usage[one].Load()
	twoUsage := t.usage[two].Load()

	var resI int

	if oneUsage > twoUsage {
		resI = two
	} else {
		resI = one
	}

	newReq := req.Clone(req.Context())
	newReq.URL.Host = t.hosts[resI]
	t.usage[resI].Add(1)

	return t.next.RoundTrip(newReq)
}

func buildL7TargetAddress(url *url.URL) *l7TargetAddress {

	return &l7TargetAddress{
		schema: url.Scheme,
		addr:   url.Hostname(),
	}
}
