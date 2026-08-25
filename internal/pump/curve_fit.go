package pump

func Interpolate(curve EfficiencyCurve, power float64) float64 {
	if len(curve.Points) == 0 {
		return 0
	}
	if power <= curve.Points[0].Power {
		return curve.Points[0].Flow
	}
	for i := 1; i < len(curve.Points); i++ {
		left := curve.Points[i-1]
		right := curve.Points[i]
		if power <= right.Power {
			if right.Power == left.Power {
				return right.Flow
			}
			ratio := (power - left.Power) / (right.Power - left.Power)
			return left.Flow + ratio*(right.Flow-left.Flow)
		}
	}
	return curve.Points[len(curve.Points)-1].Flow
}

func (p *Pump) FittedFlow(curve EfficiencyCurve, power float64) float64 {
	return Interpolate(curve, power)
}
