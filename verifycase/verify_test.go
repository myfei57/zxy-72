package verifycase

import (
	"testing"

	"desalplant/internal/pump"
	"desalplant/internal/tank"
)

func TestDspTankSwitchOrder(t *testing.T) {
	tanks := tank.NewSet("tank-a", "tank-b")
	highPressure := pump.New()
	if err := tanks.Handoff(highPressure); err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	if highPressure.Stalled {
		t.Fatalf("permeate supply stalled during tank handoff")
	}
}
