package pump

import (
	"testing"

	"desalplant/internal/brine"
)

// On a normal startup the brine valve opens and the ramp pressurizes only
// after the open state is confirmed, so the vessel is never stressed.
func TestRampPressure_PressurizesAfterValveConfirmedOpen(t *testing.T) {
	p := New()
	v := brine.NewValve()

	err := p.RampPressure(v, 60)

	if err != nil {
		t.Fatalf("expected successful ramp, got %v", err)
	}
	if !v.Open {
		t.Fatalf("brine valve should be open after ramp")
	}
	if v.Stressed {
		t.Fatalf("vessel must not be stressed when valve was open before pressurizing")
	}
	if p.Pressure != 60 {
		t.Fatalf("pressure should be 60, got %f", p.Pressure)
	}
}

// If the brine valve cannot confirm open (e.g. an emergency condition holds
// it shut), the ramp must abort without applying any pressure.
func TestRampPressure_AbortsWhenValveNotOpen(t *testing.T) {
	p := New()
	v := brine.NewValve()
	v.SetEmergency() // emergency keeps the valve from opening

	err := p.RampPressure(v, 60)

	if err != ErrValveNotOpen {
		t.Fatalf("expected ErrValveNotOpen, got %v", err)
	}
	if p.Pressure != 0 {
		t.Fatalf("pressure must not be applied on abort, got %f", p.Pressure)
	}
	if v.Stressed {
		t.Fatalf("vessel must not be stressed when ramp was aborted")
	}
}
