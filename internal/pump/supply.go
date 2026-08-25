package pump

// TrackSupply records how many product tanks are currently feeding the pump.
// A zero count stalls the pump (no permeate supply path); restoring a non-zero
// count clears the stall so the alarm reflects the live state rather than
// latching forever.
func (p *Pump) TrackSupply(openTanks int) {
	p.Supply = float64(openTanks)
	if openTanks == 0 {
		p.Stalled = true
		return
	}
	p.Stalled = false
}

// SupplyContinuous reports whether the pump currently has an open permeate
// supply path. It is used during tank switchover to confirm the newly opened
// tank is feeding the pump before the old tank is closed; if it returns false
// the switch must be aborted to avoid interrupting supply.
func (p *Pump) SupplyContinuous() bool {
	return p.Supply > 0
}
