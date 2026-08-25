package pump

type CurvePoint struct {
	Power float64
	Flow  float64
}

type EfficiencyCurve struct {
	Points []CurvePoint
}

func NewCurve(points ...CurvePoint) EfficiencyCurve {
	return EfficiencyCurve{Points: points}
}

func (c EfficiencyCurve) FlowAt(power float64) float64 {
	if len(c.Points) == 0 {
		return 0
	}
	flow := c.Points[0].Flow
	for _, point := range c.Points {
		if point.Power <= power {
			flow = point.Flow
		} else {
			break
		}
	}
	return flow
}

func (p *Pump) OperatingPoint(curve EfficiencyCurve, power float64) float64 {
	return curve.FlowAt(power)
}
