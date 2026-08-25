package pump

type Telemetry struct {
	Pressure float64
	Flow     float64
	Power    float64
}

func (p *Pump) Collect(power float64, flow float64) Telemetry {
	return Telemetry{Pressure: p.Pressure, Flow: flow, Power: power}
}

func (t Telemetry) Efficiency() float64 {
	if t.Power <= 0 {
		return 0
	}
	return t.Flow / t.Power
}
