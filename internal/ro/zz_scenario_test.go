package ro

import "testing"

// TestPermeateLatchClearsOnRecovery reproduces the field report: the
// conductivity trips the off-spec latch and on-spec permeate is dumped; when
// the conductivity alarm clears as the value returns within range, the latch
// must reset immediately — no manual alarm reset required — so on-spec
// permeate can reach the product tank instead of being dumped. Only a reset
// latch may admit permeate to the product tank.
func TestPermeateLatchClearsOnRecovery(t *testing.T) {
	perm := NewPermeate(300) // MaxCond 300; rejecting by default (safety)

	// Idle / unknown conductivity -> reject by default (safety).
	if !perm.Rejecting {
		t.Fatalf("permeate must reject by default while conductivity is unknown")
	}

	// Conductivity trips the off-spec alarm.
	perm.UpdateConductivity(350)
	if !perm.Rejecting {
		t.Fatalf("latch should trip when conductivity exceeds limit")
	}
	if g := perm.Grade(); g.Grade != "reject" || g.Safe {
		t.Fatalf("expected reject grade when over limit, got %+v", g)
	}

	// Conductivity returns to the normal range -> latch auto-clears. No manual
	// alarm reset is required to stop dumping on-spec permeate.
	perm.UpdateConductivity(120)
	if perm.Rejecting {
		t.Fatalf("latch should auto-clear once conductivity is within range")
	}
	if !perm.Grade().Safe {
		t.Fatalf("expected safe grade once conductivity is within range")
	}
}

// TestPermeateLatchRelatches ensures the latch can re-trip after clearing: once
// conductivity exceeds the limit again, dumping must resume, and at the limit
// boundary the permeate is treated as acceptable.
func TestPermeateLatchRelatches(t *testing.T) {
	perm := NewPermeate(300)

	perm.UpdateConductivity(120) // within range -> cleared
	if perm.Rejecting {
		t.Fatalf("latch should be cleared within range")
	}

	perm.UpdateConductivity(310) // back over limit -> re-trip
	if !perm.Rejecting {
		t.Fatalf("latch should re-trip when conductivity exceeds limit")
	}

	perm.UpdateConductivity(300) // exactly at limit -> acceptable
	if perm.Rejecting {
		t.Fatalf("latch should clear at the limit boundary (inclusive)")
	}
}
