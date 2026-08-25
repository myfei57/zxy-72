package ro

import "desalplant/internal/ns"

type MembraneAlarm struct {
	Cracked bool
	Fouled  bool
}

func (m *Membrane) Alarm() ns.Alarm {
	if m.Cracked {
		return ns.NewAlarm(ns.SeverityCritical, "membrane cracked")
	}
	if m.Flow < m.MinFlow {
		return ns.NewAlarm(ns.SeverityWarning, "membrane flow not ready")
	}
	return ns.NewAlarm(ns.SeverityInfo, "membrane normal")
}

func (m *Membrane) NeedsClean(differential float64, limit float64) bool {
	return differential > limit
}

func (m *Membrane) Status() MembraneAlarm {
	return MembraneAlarm{Cracked: m.Cracked, Fouled: m.Pressurized && m.Flow < m.MinFlow}
}
