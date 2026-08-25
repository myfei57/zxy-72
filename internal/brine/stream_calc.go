package brine

func (b *BrineStream) RejectFlow(feed float64) float64 {
	return feed * b.Concentration
}

func (b *BrineStream) RecoveryRate(feed float64) float64 {
	if feed <= 0 {
		return 0
	}
	return 1 - b.RejectFlow(feed)/feed
}

func (b *BrineStream) DisposalVolume(feed float64, hours float64) float64 {
	return b.RejectFlow(feed) * hours
}
