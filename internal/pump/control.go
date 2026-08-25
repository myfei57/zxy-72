package pump

import "math"

type RampProfile struct {
	From float64
	To   float64
	Step float64
}

func (p *Pump) RampProfile(profile RampProfile) float64 {
	if profile.Step <= 0 {
		return profile.To
	}
	current := profile.From
	for current < profile.To {
		current = math.Min(current+profile.Step, profile.To)
	}
	p.Pressure = current
	return current
}

func (p *Pump) Hold(pressure float64) bool {
	if pressure <= 0 {
		return false
	}
	p.Pressure = pressure
	return true
}

func (p *Pump) Trip(reason string) {
	p.tripReason = reason
	p.Running = false
	p.Stopped = true
}

func (p *Pump) TripReason() string {
	return p.tripReason
}
