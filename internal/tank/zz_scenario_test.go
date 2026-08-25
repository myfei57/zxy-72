package tank

import (
	"errors"
	"testing"

	"desalplant/internal/ro"
)

// TestProductTankDumpClearsOnRecovery reproduces the field report end-to-end:
// the off-spec latch trips and the product tank dumps; when conductivity
// returns to the normal range the latch must auto-clear so the next Fill lets
// on-spec permeate into the product tank instead of continuing to dump. Only a
// reset latch may admit permeate to the product tank.
func TestProductTankDumpClearsOnRecovery(t *testing.T) {
	perm := ro.NewPermeate(300) // MaxCond 300; rejecting by default (safety)
	tank := &ProductTank{}

	// Conductivity trips the off-spec alarm -> latch set -> dump.
	perm.UpdateConductivity(350)
	if !perm.Rejecting {
		t.Fatalf("latch should trip when conductivity exceeds limit")
	}
	if err := tank.Fill(perm); !errors.Is(err, ErrPermeateRejected) {
		t.Fatalf("over-spec permeate must be rejected, got %v", err)
	}
	if !tank.Dumping || tank.Filling {
		t.Fatalf("tank should be dumping, not filling, while latch set")
	}

	// Conductivity returns to normal range -> latch auto-clears, NO manual
	// alarm reset required.
	perm.UpdateConductivity(120)
	if perm.Rejecting {
		t.Fatalf("latch must auto-clear once conductivity is within range")
	}

	// On-spec permeate may now enter the product tank.
	if err := tank.Fill(perm); err != nil {
		t.Fatalf("on-spec permeate should be admitted once latch reset, got %v", err)
	}
	if tank.Dumping || !tank.Filling {
		t.Fatalf("tank should be filling, not dumping, once latch reset")
	}
}

// TestProductTankRelatches verifies the tank relatches the moment
// conductivity drifts back over the limit, so off-spec water is never admitted
// to the product tank.
func TestProductTankRelatches(t *testing.T) {
	perm := ro.NewPermeate(300)
	tank := &ProductTank{}

	perm.UpdateConductivity(120) // clear
	perm.UpdateConductivity(310) // re-trip
	if !perm.Rejecting {
		t.Fatalf("latch should re-trip over limit")
	}
	if err := tank.Fill(perm); !errors.Is(err, ErrPermeateRejected) {
		t.Fatalf("off-spec permeate must be rejected after re-trip, got %v", err)
	}
	if !tank.Dumping {
		t.Fatalf("tank should dump while latch relatched")
	}
}
