package tank

type Capacity struct {
	Total   float64
	Current float64
}

func (t *ProductTank) Capacity(total float64) Capacity {
	level := 0.0
	if t.Filling {
		level = total * 0.8
	}
	if t.Dumping {
		level = 0
	}
	return Capacity{Total: total, Current: level}
}

func (l *Level) Fill(target float64) {
	if target > l.Percent {
		l.Percent = target
	}
}
