package verifycase

import (
	"testing"

	"desalplant/internal/flush"
	"desalplant/internal/pump"
)

func TestDspFlushBeforeStop(t *testing.T) {
	highPressure := pump.New()
	highPressure.Running = true
	flusher := &flush.Flusher{}
	if err := highPressure.Stop(flusher); err != nil {
		t.Fatalf("stop failed: %v", err)
	}
	if !flusher.Effective {
		t.Fatalf("membrane flush was not effective before pump stopped")
	}
}
