package console

import "desalplant/internal/audit"

func (p *Plant) Events(limit int) []audit.Event {
	return p.recorder.ListEvents(limit)
}

func (p *Plant) EventCount() int {
	return p.recorder.Count()
}
