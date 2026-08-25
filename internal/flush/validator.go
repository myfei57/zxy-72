package flush

func (p FlushPlan) Valid() bool {
	if len(p.Stages) == 0 {
		return false
	}
	for _, stage := range p.Stages {
		if stage.Name == "" || stage.Seconds <= 0 {
			return false
		}
	}
	return true
}

func (p Program) Complete() bool {
	return p.Current >= len(p.Stages)
}
