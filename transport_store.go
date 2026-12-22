package l7lb

import (
	"sync"
	"sync/atomic"

	"github.com/HaptelmanovArtem/l7lb/internal/endpoints"
)

type l7Target struct {
	addr string
	port string
	used atomic.Uint64
}

type l7TargetStorage struct {
	data map[l7ConnKey][]*l7Target
	rw   sync.RWMutex
}

func (storage *l7TargetStorage) add(ck l7ConnKey) {
	storage.rw.Lock()
	defer storage.rw.Unlock()

	_, exist := storage.data[ck]
	if exist {
		return
	}

	storage.data[ck] = []*l7Target{}
}

func (storage *l7TargetStorage) setTargets(ck l7ConnKey, targets []*endpoints.Endpoint) {
	storage.rw.Lock()
	defer storage.rw.Unlock()

	_, exist := storage.data[ck]
	if !exist {
		panic("no sate exists for the connectionKey")
	}

	l7Targets := make([]*l7Target, len(targets))
	for i, target := range targets {
		l7Targets[i] = &l7Target{
			addr: target.Address,
			port: target.Port,
			used: atomic.Uint64{},
		}
	}

	storage.data[ck] = l7Targets
}
