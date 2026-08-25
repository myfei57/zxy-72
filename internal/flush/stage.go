package flush

type Stage struct {
	Name    string
	Seconds int
}

type FlushPlan struct {
	Stages []Stage
}

func (p FlushPlan) TotalSeconds() int {
	total := 0
	for _, stage := range p.Stages {
		total += stage.Seconds
	}
	return total
}

func (f *Flusher) Plan(stages []Stage) FlushPlan {
	return FlushPlan{Stages: stages}
}
