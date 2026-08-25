package intake

type IntakeTelemetry struct {
	Flow        float64
	ScreenDelta float64
}

func (p *IntakePump) Collect(flow float64, screen *Screen) IntakeTelemetry {
	return IntakeTelemetry{Flow: flow, ScreenDelta: screen.Delta}
}

func (t IntakeTelemetry) Fouled(limit float64) bool {
	return t.ScreenDelta > limit
}
