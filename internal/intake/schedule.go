package intake

type CleanSchedule struct {
	Interval int
	Last     int
}

func (c CleanSchedule) Due(now int) bool {
	return now-c.Last >= c.Interval
}

func (p *IntakePump) CleanDue(schedule CleanSchedule, now int) bool {
	return schedule.Due(now)
}
