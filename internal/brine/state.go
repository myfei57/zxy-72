package brine

type Valve struct {
	Open      bool
	Emergency bool
	Stressed  bool
}

func NewValve() *Valve {
	return &Valve{}
}
