package ns

type Telemetry struct {
	Readings []Reading `json:"readings"`
}

func (t *Telemetry) Add(sensor string, value float64) {
	t.Readings = append(t.Readings, Reading{Sensor: sensor, Value: value})
}

func (t *Telemetry) Sum() float64 {
	total := 0.0
	for _, reading := range t.Readings {
		total += reading.Value
	}
	return total
}

func (t *Telemetry) Latest(sensor string) (float64, bool) {
	for i := len(t.Readings) - 1; i >= 0; i-- {
		if t.Readings[i].Sensor == sensor {
			return t.Readings[i].Value, true
		}
	}
	return 0, false
}
