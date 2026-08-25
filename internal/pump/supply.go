package pump

func (p *Pump) TrackSupply(openTanks int) {
	p.Supply = float64(openTanks)
	if openTanks == 0 {
		p.Stalled = true
	}
}

func (p *Pump) SupplyContinuous(previous int, current int) bool {
	return previous > 0 && current > 0
}

func (p *Pump) ResetStall() {
	p.Stalled = false
}
