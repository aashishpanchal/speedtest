// Package hub holds what the UI shows and shares it with all open tabs.
package hub

import (
	"context"
	"sync"

	"speedtest/gox"

	"github.com/amorey/gochan/watch"
)

// State is everything the UI shows. Every open tab gets the same one.
type State struct {
	Running bool               `json:"running"`
	Stage   string             `json:"stage"`
	Mbps    float64            `json:"mbps"`
	Result  *gox.TestResult    `json:"result,omitzero"`
	Error   string             `json:"error"`
	Info    *gox.SystemInfo    `json:"info,omitzero"`
	System  *gox.SystemMetrics `json:"system,omitzero"`
}

// Hub holds the current state. A watch channel delivers it to the tabs: each
// receiver gets the latest value, and a slow one never blocks the test.
type Hub struct {
	mu          sync.Mutex // keeps a change and its send together
	state       State
	states      *watch.Hub[State]
	viewersMu   sync.Mutex
	viewers     int                // open tabs
	stopMonitor context.CancelFunc // set while viewers > 0
}

// New starts with an empty state: no test has run yet.
func New() *Hub {
	return &Hub{states: watch.New(State{})}
}

// Watch returns a receiver whose first value is the current state, so a tab
// opened in the middle of a test catches up at once. The caller must Close it.
func (h *Hub) Watch() *watch.Receiver[State] {
	return h.states.Receiver()
}

// update is the only way to change the state. Every change reaches all tabs.
func (h *Hub) update(change func(*State)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	change(&h.state)
	// Send only fails after a close, and this channel is never closed.
	_ = h.states.Sender().Send(h.state)
}
