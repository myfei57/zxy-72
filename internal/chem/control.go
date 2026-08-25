package chem

type DosingProfile struct {
	Rate  float64
	Flow  float64
}

func (d *Doser) DoseVolume(profile DosingProfile, seconds float64) float64 {
	return profile.Rate * profile.Flow * seconds / 3600
}

func (d *Doser) Setpoint(flow float64, target float64) float64 {
	if flow <= 0 {
		return 0
	}
	return target * flow / 1000
}
