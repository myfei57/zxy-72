package chem

type DoseSchedule struct {
	IntervalSeconds int
	Last            int
}

func (s DoseSchedule) Due(now int) bool {
	return now-s.Last >= s.IntervalSeconds
}

func (d *Doser) ScheduleDue(schedule DoseSchedule, now int) bool {
	return schedule.Due(now)
}
