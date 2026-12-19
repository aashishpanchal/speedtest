package hub

import "speedtest/gox"

// StartTest begins a test, unless one is already running: then the caller simply
// watches that one. Two tests at once would share bandwidth and both read low.
func (h *Hub) StartTest() {
	begin := false
	// Check and set in one step, so two clicks cannot start two tests.
	h.update(func(s *State) {
		if !s.Running {
			// Reset the test fields only; system metrics keep flowing.
			*s = State{Running: true, Stage: "finding", Info: s.Info, System: s.System}
			begin = true
		}
	})
	if !begin {
		return
	}
	// Not tied to any request: other tabs may be watching.
	go func() {
		err := gox.RunTest(h.publish, h.setSpeed)
		h.update(func(s *State) {
			s.Running, s.Stage, s.Mbps = false, "", 0
			if err != nil {
				s.Error = err.Error()
			}
		})
	}()
}

// Reset clears the last result for every tab. A running test is left alone, and
// Reset then returns false.
func (h *Hub) Reset() bool {
	ok := false
	h.update(func(s *State) {
		if !s.Running {
			s.Result, s.Error = nil, ""
			ok = true
		}
	})
	return ok
}

// publish moves to a new stage with a copy of the result so far.
func (h *Hub) publish(stage string, result gox.TestResult) {
	h.update(func(s *State) {
		s.Stage, s.Mbps, s.Result = stage, 0, &result
	})
}

// setSpeed shares the live speed of the running test.
func (h *Hub) setSpeed(mbps float64) {
	h.update(func(s *State) { s.Mbps = mbps })
}
