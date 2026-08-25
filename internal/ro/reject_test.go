package ro

import "testing"

// TestPermeateLatchClearsOnSpec reproduces the off-spec latch bug: the
// permeate starts rejecting (safety default), the conductivity alarm clears as
// the value returns within range, and the latch must reset immediately — no
// manual alarm reset required — so on-spec permeate can reach the product tank
// instead of being dumped.
func TestPermeateLatchClearsOnSpec(t *testing.T) {
	permeate := NewPermeate(300)

	// Plant is idle; conductivity unknown -> reject by default (safety).
	if !permeate.Rejecting {
		t.Fatalf("expected rejecting on init")
	}

	// Conductivity trips the off-spec alarm.
	permeate.UpdateConductivity(350)
	if !permeate.Rejecting {
		t.Fatalf("expected rejecting when conductivity exceeds limit")
	}
	if g := permeate.Grade(); g.Grade != "reject" || g.Safe {
		t.Fatalf("expected reject grade when over limit, got %+v", g)
	}

	// Alarm condition clears: conductivity returns to normal range. The latch
	// must reset now, without any manual alarm reset.
	permeate.UpdateConductivity(120)
	if permeate.Rejecting {
		t.Fatalf("latch should clear once conductivity is within range")
	}
	if !permeate.Grade().Safe {
		t.Fatalf("expected safe grade once conductivity is within range")
	}
}

// TestPermeateLatchTripsAgain ensures the latch can re-trip after clearing:
// once conductivity exceeds the limit again, dumping must resume.
func TestPermeateLatchTripsAgain(t *testing.T) {
	permeate := NewPermeate(300)

	permeate.UpdateConductivity(120) // within range -> cleared
	if permeate.Rejecting {
		t.Fatalf("latch should be cleared within range")
	}

	permeate.UpdateConductivity(310) // back over limit -> re-trip
	if !permeate.Rejecting {
		t.Fatalf("latch should re-trip when conductivity exceeds limit")
	}

	permeate.UpdateConductivity(300) // exactly at limit -> acceptable
	if permeate.Rejecting {
		t.Fatalf("latch should clear at the limit boundary (inclusive)")
	}
}
