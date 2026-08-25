package verifycase

import (
	"testing"

	"desalplant/internal/pump"
	"desalplant/internal/ro"
)

func TestDspPumpEfficiencyBaselineFresh(t *testing.T) {
	highPressure := pump.New()
	highPressure.Recalibrate(0.8)
	output := ro.Output{}
	got := output.Check(highPressure.Efficiency(), 100)
	if got != 80 {
		t.Fatalf("output check used stale efficiency baseline: got %v want 80", got)
	}
}
