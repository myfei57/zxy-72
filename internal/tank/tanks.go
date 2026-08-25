package tank

type Tank struct {
	ID   string
	Open bool
}

type TankSet struct {
	Current string
	Standby string
	tanks   map[string]*Tank
}

func NewSet(current string, standby string) *TankSet {
	s := &TankSet{
		Current: current,
		Standby: standby,
		tanks:   map[string]*Tank{},
	}
	s.tanks[current] = &Tank{ID: current, Open: true}
	s.tanks[standby] = &Tank{ID: standby, Open: false}
	return s
}

func (s *TankSet) OpenCount() int {
	n := 0
	for _, t := range s.tanks {
		if t.Open {
			n++
		}
	}
	return n
}
