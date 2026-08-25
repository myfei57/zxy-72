package audit

func (r *Recorder) ListEvents(limit int) []Event {
	if limit <= 0 {
		limit = r.seq
	}
	if limit > r.seq {
		limit = r.seq
	}
	events := make([]Event, 0, limit)
	for i := r.seq; i > r.seq-limit; i-- {
		var event Event
		if ok, _ := r.store.Get(eventKey(i), &event); ok {
			events = append(events, event)
		}
	}
	return events
}

func (r *Recorder) Count() int {
	return r.seq
}

func eventKey(seq int) string {
	const width = 6
	digits := "0123456789"
	buf := make([]byte, width)
	n := seq
	for i := width - 1; i >= 0; i-- {
		buf[i] = digits[n%10]
		n /= 10
	}
	return "event_" + string(buf)
}
