package pump

func (p *Pump) TrackSupply(openTanks int) {
	p.Supply = float64(openTanks)
	if openTanks == 0 {
		p.Stalled = true
	}
}
