package ro

func (a *MembraneArray) Count() int {
	return a.Stages
}

func (a *MembraneArray) StageSensors(stage string) []string {
	sensors := make([]string, 0)
	for sensor, current := range a.sensorMap {
		if current == stage {
			sensors = append(sensors, sensor)
		}
	}
	return sensors
}

func (a *MembraneArray) Sensors() map[string]string {
	out := make(map[string]string, len(a.sensorMap))
	for sensor, stage := range a.sensorMap {
		out[sensor] = stage
	}
	return out
}
