package tank

import (
	"errors"

	"desalplant/internal/pump"
)

// ErrSwitchInterrupted signals that the tank switchover was aborted because
// opening the standby tank did not restore a continuous permeate supply path.
// The previously active tank is left open so production is not lost.
var ErrSwitchInterrupted = errors.New("tank switch interrupted: supply not continuous")

// Handoff switches the active product tank from the current tank to the
// standby tank using a make-before-break sequence so the permeate supply to
// the high-pressure pump is never interrupted:
//
//  1. open the standby (new) tank first,
//  2. confirm supply is continuous before proceeding,
//  3. only then close the old tank,
//  4. swap the current/standby roles.
//
// If opening the standby tank fails to restore supply, the switch is aborted
// and the old tank is left open; the caller must surface this as a failure.
func (s *TankSet) Handoff(p *pump.Pump) error {
	// Make: open the new tank first so both tanks feed the pump momentarily.
	s.tanks[s.Standby].Open = true
	p.TrackSupply(s.OpenCount())

	// Confirm the new tank is actually supplying before dropping the old one.
	if !p.SupplyContinuous() {
		// Abort: keep the old tank open, isolate the standby, and report the
		// interrupted switch so the operator knows production was at risk.
		s.tanks[s.Standby].Open = false
		p.TrackSupply(s.OpenCount())
		return ErrSwitchInterrupted
	}

	// Break: now that supply is confirmed continuous, close the old tank.
	s.tanks[s.Current].Open = false
	p.TrackSupply(s.OpenCount())

	s.Current, s.Standby = s.Standby, s.Current
	return nil
}
