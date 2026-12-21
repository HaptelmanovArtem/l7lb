package l7lb

type L7TransportConfig struct {
	Enabled       bool
	IncludedHosts []string
}

type l7TargetAddress struct {
	schema string
	addr   string
}

type l7TransportConfigInternal struct {
	enabled   bool
	addresses []*l7TargetAddress
}
