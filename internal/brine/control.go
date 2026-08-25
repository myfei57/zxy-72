package brine

type RecoveryTarget struct {
	Setpoint float64
	Actual   float64
}

func (t RecoveryTarget) Deviation() float64 {
	return t.Actual - t.Setpoint
}

func (v *Valve) PositionFor(recovery float64) string {
	if v.Emergency {
		return "emergency"
	}
	if recovery >= 45 {
		return "closed"
	}
	return "open"
}

func (v *Valve) SetEmergency() {
	v.Emergency = true
}

func (v *Valve) ReleaseEmergency() {
	v.Emergency = false
}
