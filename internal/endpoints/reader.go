package endpoints

import "context"

type Endpoint struct {
	Address string
	Port    string
}

type EndpointsReaderer interface {
	Endpoints(ctx context.Context, service string) ([]*Endpoint, error)
}
