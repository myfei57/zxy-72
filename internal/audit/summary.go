package audit

func (r *Recorder) Summary() map[string]int {
	summary := map[string]int{}
	for _, event := range r.ListEvents(0) {
		summary[event.Kind]++
	}
	return summary
}

func (r *Recorder) Recent(kind string, limit int) []Event {
	out := make([]Event, 0)
	for _, event := range r.ListEvents(0) {
		if event.Kind == kind {
			out = append(out, event)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}
