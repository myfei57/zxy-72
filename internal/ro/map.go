package ro

import (
	"errors"
	"fmt"
)

var errInvalidStages = errors.New("invalid membrane stages")

type MembraneArray struct {
	Stages    int
	sensorMap map[string]string
}

func NewArray(stages int) *MembraneArray {
	a := &MembraneArray{}
	a.setStages(stages)
	return a
}

func (a *MembraneArray) Regroup(stages int) error {
	if stages <= 0 {
		return errInvalidStages
	}
	a.Stages = stages
	a.refreshMap()
	return nil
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

func (a *MembraneArray) MapFresh() bool {
	for i := 1; i <= a.Stages; i++ {
		if a.sensorMap[fmt.Sprintf("s%d", i)] == "" {
			return false
		}
	}
	return true
}

func (a *MembraneArray) StageCount() int {
	return a.Stages
}
