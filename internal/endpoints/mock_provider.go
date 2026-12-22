package endpoints

import (
	"context"
	"sync/atomic"
)

type MockEndpointsReaderer struct {
	endpoints atomic.Value
}

func (r *MockEndpointsReaderer) Set(endpoints []*Endpoint) {
	r.endpoints.Store(endpoints)
}

func (r *MockEndpointsReaderer) Endpoints(ctx context.Context, service string) ([]*Endpoint, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return r.endpoints.Load().([]*Endpoint), nil
}
