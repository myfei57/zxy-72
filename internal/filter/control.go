package filter

type BackwashSchedule struct {
	IntervalSeconds int
	LastSeconds     int
}

func (f *MediaFilter) NeedsBackwash(drop float64, limit float64) bool {
	return drop > limit || !f.Backwashed
}

func (f *MediaFilter) Schedule(now int) BackwashSchedule {
	return BackwashSchedule{IntervalSeconds: 300, LastSeconds: now}
}

func (s BackwashSchedule) Due(now int) bool {
	return now-s.LastSeconds >= s.IntervalSeconds
}
