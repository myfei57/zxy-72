package pump

import "desalplant/internal/ns"

func (p *Pump) Alarm() ns.Alarm {
	if p.Stalled {
		return ns.NewAlarm(ns.SeverityCritical, "pump supply stalled")
	}
	if p.Pressure > 70 {
		return ns.NewAlarm(ns.SeverityWarning, "pump pressure high")
	}
	return ns.NewAlarm(ns.SeverityInfo, "pump normal")
}
