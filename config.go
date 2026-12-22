package l7lb

type L7TransportConfig struct {
	Enabled       bool
	IncludedHosts []string
}

type l7ConnKey struct {
	addr string
	port string
}

type l7TransportConfigInternal struct {
	enabled   bool
	addresses []*l7ConnKey
}
