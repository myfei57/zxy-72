package filter

type BackwashCycle struct {
	Completed    bool
	PressureDrop float64
}

func (f *MediaFilter) StartBackwash(flow float64) BackwashCycle {
	f.Backwashed = false
	return BackwashCycle{Completed: false, PressureDrop: f.PressureDrop(flow)}
}

func (f *MediaFilter) FinishBackwash() {
	f.Backwashed = true
}

func (f *MediaFilter) PressureDrop(flow float64) float64 {
	if flow <= 0 {
		return 0
	}
	if f.Backwashed {
		return flow * 0.18
	}
	return flow * 0.42
}
