package console

import "desalplant/internal/ns"

func (p *Plant) Alarms() []ns.Alarm {
	return []ns.Alarm{
		p.chemTank.Alarm(),
		p.hpPump.Alarm(),
		p.level.Alarm(),
	}
}
