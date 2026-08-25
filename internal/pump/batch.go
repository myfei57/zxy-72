package pump

type RunRecord struct {
	Pressure float64
	Flow     float64
}

func (p *Pump) RecordRun(pressure float64, flow float64) RunRecord {
	p.Pressure = pressure
	return RunRecord{Pressure: pressure, Flow: flow}
}

func (r RunRecord) SpecificEnergy() float64 {
	if r.Flow <= 0 {
		return 0
	}
	return r.Pressure / r.Flow
}

func (r RunRecord) Stable(tolerance float64) bool {
	return r.Flow > tolerance
}
