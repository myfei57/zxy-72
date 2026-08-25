package flush

type Program struct {
	Stages  []Stage
	Current int
}

func NewProgram(stages []Stage) Program {
	return Program{Stages: stages}
}

func (p *Program) Advance() bool {
	if p.Current >= len(p.Stages) {
		return false
	}
	p.Current++
	return true
}

func (p *Program) Remaining() int {
	if p.Current >= len(p.Stages) {
		return 0
	}
	return len(p.Stages) - p.Current
}
