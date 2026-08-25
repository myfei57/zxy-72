package verifycase

import (
	"testing"

	"desalplant/internal/filter"
	"desalplant/internal/intake"
)

func TestDspIntakeGateOrder(t *testing.T) {
	intakePump := &intake.IntakePump{Running: true}
	rack := &filter.Rack{}
	if err := intakePump.Shutdown(rack); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}
	if rack.Blocked {
		t.Fatalf("trash rack blocked because rinse ran after pump stopped")
	}
}
