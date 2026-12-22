package l7lb

import (
	"time"

	"github.com/HaptelmanovArtem/l7lb/internal/endpoints"
)

type L7TransportConfig struct {
	Enabled         bool
	IncludedHosts   []string
	Reader          endpoints.EndpointsReaderer
	RefreshInterval time.Duration
}

type l7ConnKey struct {
	addr string
	port string
}
