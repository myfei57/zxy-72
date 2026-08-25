package console

import "testing"

// TestShutdownFlushesBeforePumpStop exercises the full plant shutdown flow and
// asserts the membrane flush is confirmed effective against a running
// high-pressure pump BEFORE the pump is set to stopped. Stopping the pump
// before the flush takes effect leaves brine-side salts to crystallize on the
// membrane surface.
func TestShutdownFlushesBeforePumpStop(t *testing.T) {
	plant := NewPlant("../../data/test_shutdown.json")

	if err := plant.Start(); err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if !plant.hpPump.Running {
		t.Fatalf("precondition: hp pump must be running after start")
	}

	if err := plant.Shutdown(); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	// The flush must have run and been effective against a running pump, then
	// the pump was stopped afterwards.
	if !plant.flusher.Started {
		t.Fatalf("shutdown: membrane flush never ran")
	}
	if !plant.flusher.Effective {
		t.Fatalf("shutdown: flush was not effective (pump was already stopped when flush ran)")
	}
	if !plant.hpPump.Stopped {
		t.Fatalf("shutdown: hp pump not marked stopped after effective flush")
	}
}
