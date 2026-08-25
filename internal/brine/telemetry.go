package brine

type StreamTelemetry struct {
	Flow          float64
	Concentration float64
}

func (b *BrineStream) Collect(flow float64) StreamTelemetry {
	return StreamTelemetry{Flow: flow, Concentration: b.Concentration}
}

func (t StreamTelemetry) Recovery() float64 {
	if t.Flow <= 0 {
		return 0
	}
	return t.Flow / (t.Flow + t.Concentration)
}
