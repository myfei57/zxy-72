package tank

type Level struct {
	Percent float64
}

func (l *Level) Update(value float64) {
	l.Percent = value
}
