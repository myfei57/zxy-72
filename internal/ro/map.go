package ro

import "fmt"

type MembraneArray struct {
	Stages    int
	sensorMap map[string]string
}

func NewArray(stages int) *MembraneArray {
	a := &MembraneArray{}
	a.setStages(stages)
	return a
}

func (a *MembraneArray) Regroup(stages int) {
	a.Stages = stages
}

func (a *MembraneArray) setStages(stages int) {
	a.Stages = stages
	a.refreshMap()
}

func (a *MembraneArray) refreshMap() {
	a.sensorMap = make(map[string]string)
	for i := 1; i <= a.Stages; i++ {
		a.sensorMap[fmt.Sprintf("s%d", i)] = fmt.Sprintf("stage%d", i)
	}
}

func (a *MembraneArray) SensorStage(sensor string) string {
	return a.sensorMap[sensor]
}

func (a *MembraneArray) LastStage() string {
	return fmt.Sprintf("stage%d", a.Stages)
}
