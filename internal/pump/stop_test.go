package pump

import (
	"errors"
	"testing"

	"desalplant/internal/flush"
)

// TestStopFlushBeforeStop asserts the core shutdown invariant: the membrane
// flush must run while the high-pressure pump is still running and be confirmed
// effective BEFORE the pump is set to stopped. Stopping the pump against an
// unflushed membrane leaves brine-side salts to crystallize on the membrane
// surface, so a failed flush must leave the pump running for retry.
func TestStopFlushBeforeStop(t *testing.T) {
	// Pump never started / already stopped: must refuse and not mark stopped.
	p := New()
	f := &flush.Flusher{}

	if err := p.Stop(f); !errors.Is(err, ErrFlushNotEffective) {
		t.Fatalf("unstarted pump: want ErrFlushNotEffective, got %v", err)
	}
	if p.Stopped {
		t.Fatalf("unstarted pump: must not be marked stopped before flush takes effect")
	}
	if f.Started {
		t.Fatalf("unstarted pump: flush must not run against a stopped pump")
	}

	// Pump running: flush must be confirmed effective, then the pump stops.
	p2 := New()
	p2.Running = true // emulate the Ramp() start transition
	f2 := &flush.Flusher{}

	if err := p2.Stop(f2); err != nil {
		t.Fatalf("running pump: unexpected error %v", err)
	}
	if !f2.Started || !f2.Effective {
		t.Fatalf("running pump: flush must run and be effective against a running pump (started=%v effective=%v)", f2.Started, f2.Effective)
	}
	if p2.Running || !p2.Stopped {
		t.Fatalf("running pump: after effective flush, pump must be stopped (running=%v stopped=%v)", p2.Running, p2.Stopped)
	}
}
