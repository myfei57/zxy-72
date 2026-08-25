package verifycase

import (
	"testing"

	"desalplant/internal/pump"
	"desalplant/internal/ro"
)

func TestDspMembraneMapFresh(t *testing.T) {
	array := ro.NewArray(2)
	array.Regroup(3)
	highPressure := pump.New()
	got := highPressure.Differential(array, map[string]float64{"s3": 5.0})
	if got != 5.0 {
		t.Fatalf("differential used stale sensor map: got %v want 5.0", got)
	}
}
