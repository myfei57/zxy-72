package tank

import (
	"errors"

	"desalplant/internal/pump"
)

type HandoffGate struct {
	opened bool
	closed bool
}

func NewHandoffGate() *HandoffGate {
	return &HandoffGate{}
}

func (g *HandoffGate) OpenStandby(s *TankSet) {
	s.tanks[s.Standby].Open = true
	g.opened = true
}

func (g *HandoffGate) CloseCurrent(s *TankSet) {
	s.tanks[s.Current].Open = false
	g.closed = true
}

func (g *HandoffGate) Complete() bool {
	return g.opened && g.closed
}

func (s *TankSet) Handoff(p *pump.Pump) error {
	gate := NewHandoffGate()
	previous := s.OpenCount()
	gate.OpenStandby(s)
	p.TrackSupply(s.OpenCount())
	if !p.SupplyContinuous(previous, s.OpenCount()) {
		return errors.New("supply interrupted during tank handoff")
	}
	gate.CloseCurrent(s)
	p.TrackSupply(s.OpenCount())
	if !p.SupplyContinuous(s.OpenCount(), s.OpenCount()) {
		return errors.New("supply interrupted after tank close")
	}
	if !gate.Complete() {
		return errors.New("tank handoff incomplete")
	}
	s.Current, s.Standby = s.Standby, s.Current
	p.ResetStall()
	return nil
}
