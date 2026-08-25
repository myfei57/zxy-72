package ro

type Recovery struct {
	Alarm bool
	rate  float64
}

func (r *Recovery) ClearAlarm() {
	r.Alarm = false
}

func (r *Recovery) Active() bool {
	return r.Alarm
}
