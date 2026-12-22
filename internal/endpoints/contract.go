package endpoints

var addressTypeValues []string = []string{
	"FQDN",
	"IPv4",
	"IPv6",
}

type (
	endpointSliceList struct {
		apiVersion string
		kind       string
		items      []*endpointSlice
	}
	endpointSlice struct {
		addressType string
		apiVersion  string
		kind        string
		endpoints   []*endpoint
	}
	endpoint struct {
		addresses string
		hostname  string
	}
)
