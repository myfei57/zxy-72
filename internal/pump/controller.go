package pump

func (p *Pump) Idle() {
	p.Running = false
	p.Stopped = true
	p.Pressure = 0
}
