package filter

type MediaFilter struct {
	Backwashed bool
}

func (f *MediaFilter) Backwash() {
	f.Backwashed = true
}

func (f *MediaFilter) Ready() bool {
	return f.Backwashed
}
