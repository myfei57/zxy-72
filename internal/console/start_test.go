package console

import (
	"path/filepath"
	"testing"

	"desalplant/internal/ns"
	"desalplant/internal/pump"
)

// tempStore returns a Plant backed by a temp-file store so Start() can run its
// audit recorder without touching the real data directory.
func tempStore(t *testing.T) *Plant {
	t.Helper()
	dir := t.TempDir()
	return NewPlant(filepath.Join(dir, "plant.json"))
}

// On a normal startup the brine valve must be confirmed open before any
// pressure is built, so the membrane vessel is never dead-headed against a
// blocked outlet.
func TestStart_PressurizesOnlyAfterBrineValveConfirmedOpen(t *testing.T) {
	p := tempStore(t)

	if err := p.Start(); err != nil {
		t.Fatalf("expected successful start, got %v", err)
	}

	if !p.valve.Open {
		t.Fatalf("brine valve should be open after start")
	}
	if p.valve.Stressed {
		t.Fatalf("vessel must not be stressed when valve was open before pressurizing")
	}
	if p.hpPump.Pressure != 60 {
		t.Fatalf("pressure should be 60 after start, got %f", p.hpPump.Pressure)
	}
	if p.state != ns.StateRunning {
		t.Fatalf("plant should be running after successful start, got %s", p.state.String())
	}
}

// If the brine valve cannot confirm open (e.g. an emergency condition holds it
// shut), Start() must abort this pressurization without applying any pressure
// and must not enter the running state.
func TestStart_AbortsWhenBrineValveNotOpen(t *testing.T) {
	p := tempStore(t)
	p.valve.SetEmergency() // emergency keeps the valve from opening

	err := p.Start()
	if err != pump.ErrValveNotOpen {
		t.Fatalf("expected ErrValveNotOpen, got %v", err)
	}
	if p.hpPump.Pressure != 0 {
		t.Fatalf("pressure must not be applied on aborted start, got %f", p.hpPump.Pressure)
	}
	if p.valve.Stressed {
		t.Fatalf("vessel must not be stressed when start was aborted")
	}
	if p.membrane.Cracked {
		t.Fatalf("membrane must not be cracked when start was aborted before pressurizing")
	}
	if p.state == ns.StateRunning {
		t.Fatalf("plant must not be running after an aborted start")
	}
}
