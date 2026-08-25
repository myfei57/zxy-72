package intake

type Feed struct {
	Flowing    bool
	ChemActive bool
	Scaled     bool
}

func (f *Feed) StartFeed() {
	f.Flowing = true
}

func (f *Feed) StopFeed() {
	f.Flowing = false
	f.Scaled = !f.ChemActive
}

func (f *Feed) SetChemActive(active bool) {
	f.ChemActive = active
}
