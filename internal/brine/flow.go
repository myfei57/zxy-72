package brine

type BrineStream struct {
	Concentration float64
}

func (b *BrineStream) Recover(flow float64) float64 {
	return flow / (flow + b.Concentration)
}

func (b *BrineStream) EmergencyFlow() float64 {
	return b.Concentration * 3
}
