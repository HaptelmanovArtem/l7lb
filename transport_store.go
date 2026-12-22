package l7lb

import (
	"net/url"
	"sync"
	"sync/atomic"
)

type l7TargetState struct {
	targets []*l7Target
	rwLock  *sync.RWMutex
}

type l7Target struct {
	addr url.URL
	used atomic.Uint64
}

type l7TargetStorage struct {
	data map[l7ConnKey]l7TargetState
}

func (storage *l7TargetStorage) add(ck l7ConnKey) {
	_, exist := storage.data[ck]
	if exist {
		return
	}

	storage.data[ck] = l7TargetState{
		rwLock: &sync.RWMutex{},
	}
}

func (storage *l7TargetStorage) addTraget(ck l7ConnKey, addr *url.URL) {
	state, exist := storage.data[ck]
	if !exist {
		panic("no sate exists for the connectionKey")
	}

	state.rwLock.Lock()
	defer state.rwLock.Unlock()

	state.targets = append(state.targets, &l7Target{
		addr: *addr,
		used: atomic.Uint64{},
	})

}
