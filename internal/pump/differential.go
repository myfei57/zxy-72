package pump

import "desalplant/internal/ro"

func (p *Pump) Differential(a *ro.MembraneArray, readings map[string]float64) float64 {
	last := a.LastStage()
	total := 0.0
	for sensor, value := range readings {
		if a.SensorStage(sensor) == last {
			total += value
		}
	}
	return total
}
