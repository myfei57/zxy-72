package verifycase

import (
	"testing"

	"desalplant/internal/pump"
	"desalplant/internal/ro"
)

func TestDspPumpAfterRoFlow(t *testing.T) {
	membrane := ro.NewMembrane(0, 50)
	highPressure := pump.New()
	err := highPressure.Ramp(membrane, 60)
	if membrane.Cracked {
		t.Fatalf("membrane cracked before flow confirmation")
	}
	if err == nil {
		t.Fatalf("ramp must refuse when flow is not confirmed")
	}
}
