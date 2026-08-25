package pump

func BuildCurve(points [][2]float64) EfficiencyCurve {
	curve := EfficiencyCurve{Points: make([]CurvePoint, 0, len(points))}
	for _, point := range points {
		curve.Points = append(curve.Points, CurvePoint{Power: point[0], Flow: point[1]})
	}
	return curve
}

func (c EfficiencyCurve) MinPower() float64 {
	if len(c.Points) == 0 {
		return 0
	}
	min := c.Points[0].Power
	for _, point := range c.Points {
		if point.Power < min {
			min = point.Power
		}
	}
	return min
}

func (c EfficiencyCurve) MaxPower() float64 {
	if len(c.Points) == 0 {
		return 0
	}
	max := c.Points[0].Power
	for _, point := range c.Points {
		if point.Power > max {
			max = point.Power
		}
	}
	return max
}

func (c EfficiencyCurve) Span() float64 {
	return c.MaxPower() - c.MinPower()
}
