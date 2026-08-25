package ro

type Batch struct {
	ID            string
	Permeate      float64
	Conductivity  float64
}

func (b *Batch) Acceptable(maxCond float64) bool {
	return b.Conductivity <= maxCond
}

func (b *Batch) Yield(feed float64) float64 {
	if feed <= 0 {
		return 0
	}
	return b.Permeate / feed * 100
}

func (b *Batch) Blend(other Batch, weight float64) Batch {
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	return Batch{
		Permeate:     b.Permeate*(1-weight) + other.Permeate*weight,
		Conductivity: b.Conductivity*(1-weight) + other.Conductivity*weight,
	}
}
