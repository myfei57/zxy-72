package tank

import "desalplant/internal/ns"

func (l *Level) Alarm() ns.Alarm {
	if l.Percent >= 90 {
		return ns.NewAlarm(ns.SeverityWarning, "tank level high")
	}
	if l.Percent <= 10 {
		return ns.NewAlarm(ns.SeverityCritical, "tank level low")
	}
	return ns.NewAlarm(ns.SeverityInfo, "tank level normal")
}
