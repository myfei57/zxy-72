package ns

type Reading struct {
	Sensor string
	Value  float64
}

type PlantState int

const (
	StateIdle PlantState = iota
	StateRunning
	StateStopping
)

func (s PlantState) String() string {
	switch s {
	case StateRunning:
		return "running"
	case StateStopping:
		return "stopping"
	default:
		return "idle"
	}
}
