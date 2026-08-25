package tank

type LevelBand struct {
	Low  float64
	High float64
}

func (l *Level) Within(band LevelBand) bool {
	return l.Percent >= band.Low && l.Percent <= band.High
}

func (l *Level) Trend(previous float64) float64 {
	return l.Percent - previous
}

func (s *TankSet) ActiveID() string {
	return s.Current
}
