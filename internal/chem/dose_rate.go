package chem

type DoseRate struct {
	PPM float64
}

func (d *Doser) SetDoseRate(rate DoseRate) float64 {
	d.Dosing = true
	return rate.PPM
}

func (d *Doser) TargetDose(flow float64, rate float64) float64 {
	return flow * rate / 1000
}
