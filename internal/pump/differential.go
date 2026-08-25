package pump

import "desalplant/internal/ro"

func (p *Pump) Differential(a *ro.MembraneArray, readings map[string]float64) float64 {
	if !differentialValid(a) {
		return 0
	}
	last := a.LastStage()
	total := 0.0
	for sensor, value := range readings {
		if a.SensorStage(sensor) == last {
			total += value
		}
	}
	return total
}

func differentialValid(a *ro.MembraneArray) bool {
	return a.MapFresh() && a.StageCount() > 0
}
