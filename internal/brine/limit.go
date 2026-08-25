package brine

type RecoveryLimit struct {
	Min float64
	Max float64
}

func (l RecoveryLimit) Clamp(value float64) float64 {
	if value < l.Min {
		return l.Min
	}
	if value > l.Max {
		return l.Max
	}
	return value
}

func (v *Valve) RecoveryPosition(recovery float64, limit RecoveryLimit) string {
	clamped := limit.Clamp(recovery)
	if v.Emergency {
		return "emergency"
	}
	if clamped >= limit.Max {
		return "throttled"
	}
	return "open"
}
