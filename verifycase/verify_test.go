package verifycase

import (
	"testing"

	"desalplant/internal/chem"
	"desalplant/internal/intake"
)

func TestDspAntiscalantStopOrder(t *testing.T) {
	feed := &intake.Feed{Flowing: true, ChemActive: true}
	doser := &chem.Doser{Dosing: true}
	if err := doser.Stop(feed); err != nil {
		t.Fatalf("stop failed: %v", err)
	}
	if feed.Scaled {
		t.Fatalf("residual antiscalant scaled the membrane surface")
	}
}
