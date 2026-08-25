package console

import (
	"errors"
	"testing"

	"desalplant/internal/ro"
)

// newTestPlant builds a Plant whose store lives in the OS temp dir so a
// failing or repeated test run never touches the on-disk plant.json shipped
// with the project.
func newTestPlant(t *testing.T) *Plant {
	t.Helper()
	dir := t.TempDir()
	return NewPlant(dir + "/plant.json")
}

// TestStart_WithholdsPressureWhenFlowLow reproduces the reported startup
// defect: the high-pressure pump must not build pressure until membrane feed
// flow meets the minimum. With the feed still below the membrane minimum,
// Start must refuse to pressurize, return ro.ErrFlowLow, and leave the
// pressure vessel intact (not cracked).
func TestStart_WithholdsPressureWhenFlowLow(t *testing.T) {
	p := newTestPlant(t)

	// Fresh feed delivers no flow yet, so the membrane minimum is unmet.
	if p.membrane.Flow >= p.membrane.MinFlow {
		t.Fatalf("precondition: membrane flow %.1f should be below min %.1f",
			p.membrane.Flow, p.membrane.MinFlow)
	}

	err := p.Start()
	if !errors.Is(err, ro.ErrFlowLow) {
		t.Fatalf("Start with insufficient flow: want %v, got %v", ro.ErrFlowLow, err)
	}

	// Pressure must not have been built against the dry membrane.
	if p.hpPump.Pressure != 0 {
		t.Fatalf("high-pressure pump pressurized on low flow: pressure=%.1f", p.hpPump.Pressure)
	}
	if p.membrane.Pressurized {
		t.Fatal("membrane was pressurized despite low flow")
	}
	if p.membrane.Cracked {
		t.Fatal("pressure vessel cracked: ramp ran before flow was adequate")
	}
}

// TestStart_RetrySucceedsAfterFlowArrives covers the retry requirement: once
// feed flow reaches the membrane minimum, a subsequent Start must build
// pressure and the vessel must remain intact.
func TestStart_RetrySucceedsAfterFlowArrives(t *testing.T) {
	p := newTestPlant(t)

	// First attempt: flow is below minimum, so pressure is withheld.
	if err := p.Start(); !errors.Is(err, ro.ErrFlowLow) {
		t.Fatalf("first Start: want %v, got %v", ro.ErrFlowLow, err)
	}
	if p.membrane.Cracked {
		t.Fatal("vessel cracked on the withheld first attempt")
	}

	// Operator ramps feed up to the membrane minimum, then retries Start.
	p.feed.SetFlow(p.membrane.MinFlow)

	if err := p.Start(); err != nil {
		t.Fatalf("retry Start after flow arrived: want nil, got %v", err)
	}
	if p.hpPump.Pressure == 0 {
		t.Fatal("high-pressure pump did not build pressure once flow was adequate")
	}
	if !p.membrane.Pressurized {
		t.Fatal("membrane was not pressurized after flow arrived")
	}
	if p.membrane.Cracked {
		t.Fatal("pressure vessel cracked even though flow met the minimum")
	}
}
