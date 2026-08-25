package chem

import "desalplant/internal/ns"

func (t *ChemicalTank) Alarm() ns.Alarm {
	if t.Level <= 10 {
		return ns.NewAlarm(ns.SeverityWarning, "chemical tank level low")
	}
	return ns.NewAlarm(ns.SeverityInfo, "chemical tank level normal")
}
