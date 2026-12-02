package layout

import (
	"sync"
	"sync/atomic"
)

// Clone returns a deep copy of a LayoutConfig so callers can safely mutate scenes/widgets without data races.
func (c LayoutConfig) Clone() LayoutConfig {
	cp := c
	if c.AutoRotate != nil {
		v := *c.AutoRotate
		cp.AutoRotate = &v
	}
	if c.Settings != nil {
		s := *c.Settings
		cp.Settings = &s
	}
	if c.NightMode != nil {
		nm := *c.NightMode
		cp.NightMode = &nm
	}
	if len(c.Scenes) > 0 {
		cp.Scenes = make([]Scene, len(c.Scenes))
		for i, sc := range c.Scenes {
			scCopy := sc
			if len(sc.Widgets) > 0 {
				scCopy.Widgets = make([]Widget, len(sc.Widgets))
				for j, w := range sc.Widgets {
					wCopy := w
					if len(w.Dimensions) > 0 {
						wCopy.Dimensions = append([]string(nil), w.Dimensions...)
					}
					if w.Decimals != nil {
						v := *w.Decimals
						wCopy.Decimals = &v
					}
					if w.Min != nil {
						v := *w.Min
						wCopy.Min = &v
					}
					if w.Max != nil {
						v := *w.Max
						wCopy.Max = &v
					}
					if w.ShowGrid != nil {
						v := *w.ShowGrid
						wCopy.ShowGrid = &v
					}
					if w.Smooth != nil {
						v := *w.Smooth
						wCopy.Smooth = &v
					}
					if w.Data != nil {
						d := *w.Data
						wCopy.Data = &d
					}
					scCopy.Widgets[j] = wCopy
				}
			}
			cp.Scenes[i] = scCopy
		}
	}
	return cp
}

// Store holds the active LayoutConfig with lock-free reads and change subscriptions.
type Store struct {
	v atomic.Value // *LayoutConfig

	subMu sync.Mutex
	subs  map[uint64]func(LayoutConfig)
	seq   uint64
}

// Get returns a deep copy of the current layout (default if unset).
func (s *Store) Get() LayoutConfig {
	x := s.v.Load()
	if x == nil {
		return DefaultLayout()
	}
	return x.(*LayoutConfig).Clone()
}

// Put atomically replaces the active layout and notifies subscribers.
func (s *Store) Put(c LayoutConfig) {
	cp := c.Clone()
	s.v.Store(&cp)

	s.subMu.Lock()
	fns := make([]func(LayoutConfig), 0, len(s.subs))
	for _, fn := range s.subs {
		fns = append(fns, fn)
	}
	s.subMu.Unlock()

	for _, fn := range fns {
		fn(cp.Clone())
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
