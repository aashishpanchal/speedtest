package hub

import (
	"context"
	"sync"
	"time"

	"speedtest/gox"
)

// Host details do not change, so they are read once, when first needed.
var systemInfo = sync.OnceValue(gox.GetSystemInfo)

// Join counts a new tab. The first one starts the monitor.
func (h *Hub) Join() {
	h.viewersMu.Lock()
	defer h.viewersMu.Unlock()
	h.viewers++
	if h.viewers == 1 {
		ctx, cancel := context.WithCancel(context.Background())
		h.stopMonitor = cancel
		go h.monitor(ctx)
	}
}

// Leave counts a closed tab. The last one stops the monitor, so nothing is
// collected while nobody is watching.
func (h *Hub) Leave() {
	h.viewersMu.Lock()
	defer h.viewersMu.Unlock()
	h.viewers--
	if h.viewers == 0 {
		h.stopMonitor()
		// Do not show old numbers to the next visitor.
		h.update(func(s *State) { s.System = nil })
	}
}

// monitor publishes system metrics every second until ctx is cancelled.
func (h *Hub) monitor(ctx context.Context) {
	info := systemInfo()
	h.update(func(s *State) { s.Info = &info })
	// CPU and network rates are measured since the previous reading. Take one
	// now and discard it, so the first published value covers only one second.
	gox.GetSystemMetrics()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			metrics := gox.GetSystemMetrics()
			h.update(func(s *State) {
				// The last tab may have left while we were reading.
				if ctx.Err() == nil {
					s.System = &metrics
				}
			})
		}
	}
}
