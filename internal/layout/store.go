package layout

import (
	"sync"
	"sync/atomic"
)

// Store holds the active LayoutConfig with lock-free reads and change subscriptions.
type Store struct {
	v atomic.Value // *LayoutConfig

	subMu sync.Mutex
	subs  map[uint64]func(LayoutConfig)
	seq   uint64
}

// Get returns a shallow copy of the current layout (default if unset).
func (s *Store) Get() LayoutConfig {
	x := s.v.Load()
	if x == nil {
		return DefaultLayout()
	}
	return *(x.(*LayoutConfig))
}

// Put atomically replaces the active layout and notifies subscribers.
func (s *Store) Put(c LayoutConfig) {
	cp := c
	s.v.Store(&cp)

	s.subMu.Lock()
	fns := make([]func(LayoutConfig), 0, len(s.subs))
	for _, fn := range s.subs {
		fns = append(fns, fn)
	}
	s.subMu.Unlock()

	for _, fn := range fns {
		fn(cp)
	}
}

// Ptr returns a read-only pointer to the current layout snapshot.
func (s *Store) Ptr() *LayoutConfig {
	x := s.v.Load()
	if x == nil {
		d := DefaultLayout()
		return &d
	}
	return x.(*LayoutConfig)
}

// Subscribe registers a callback invoked whenever Put updates the layout.
func (s *Store) Subscribe(fn func(LayoutConfig)) (unsubscribe func()) {
	s.subMu.Lock()
	if s.subs == nil {
		s.subs = make(map[uint64]func(LayoutConfig))
	}
	s.seq++
	id := s.seq
	s.subs[id] = fn
	s.subMu.Unlock()

	return func() {
		s.subMu.Lock()
		delete(s.subs, id)
		s.subMu.Unlock()
	}
}
