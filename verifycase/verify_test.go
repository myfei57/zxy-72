package verifycase

import (
	"testing"

	"desalplant/internal/brine"
	"desalplant/internal/pump"
)

func TestDspBrineValveOrder(t *testing.T) {
	valve := brine.NewValve()
	highPressure := pump.New()
	if err := highPressure.RampPressure(valve, 60); err != nil {
		t.Fatalf("ramp failed: %v", err)
	}
	if valve.Stressed {
		t.Fatalf("membrane housing stressed because valve opened after pressure")
	}
}
