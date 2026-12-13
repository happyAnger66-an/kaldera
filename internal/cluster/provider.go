package cluster

import (
	"context"
	"sync"
	"time"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
)

// Snapshotter periodically captures a Snapshot and caches it for readers.
// Polling (rather than informers) keeps it simple and robust against watch
// reconnects; the interval is small enough for an ops overview page.
type Snapshotter struct {
	kube     kubernetes.Interface
	dyn      dynamic.Interface
	interval time.Duration

	mu   sync.RWMutex
	snap *Snapshot
	err  error
}

// NewSnapshotter returns a Snapshotter backed by the given clients. dyn may be
// nil, in which case queues come back empty.
func NewSnapshotter(kube kubernetes.Interface, dyn dynamic.Interface) *Snapshotter {
	return &Snapshotter{kube: kube, dyn: dyn, interval: 5 * time.Second}
}

// SetInterval overrides the poll interval (mainly for tests).
func (s *Snapshotter) SetInterval(d time.Duration) { s.interval = d }

// Run refreshes the snapshot until ctx is cancelled. The first refresh happens
// immediately so Current() is populated soon after startup.
func (s *Snapshotter) Run(ctx context.Context) {
	s.refresh(ctx)
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.refresh(ctx)
		}
	}
}

func (s *Snapshotter) refresh(ctx context.Context) {
	snap, err := s.Capture(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		// Keep the last good snapshot; just record the error.
		s.err = err
		return
	}
	s.snap = snap
	s.err = nil
}

// Current returns the latest snapshot and any error from the last refresh.
func (s *Snapshotter) Current() (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap, s.err
}
