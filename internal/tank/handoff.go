package tank

import "desalplant/internal/pump"

func (s *TankSet) Handoff(p *pump.Pump) error {
	s.tanks[s.Current].Open = false
	p.TrackSupply(s.OpenCount())
	s.tanks[s.Standby].Open = true
	p.TrackSupply(s.OpenCount())
	s.Current, s.Standby = s.Standby, s.Current
	return nil
}
