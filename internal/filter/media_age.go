package filter

type MediaAge struct {
	Days  int
	Limit int
}

func (a MediaAge) Expired() bool {
	return a.Days >= a.Limit
}

func (f *MediaFilter) Age(age MediaAge) bool {
	return age.Expired()
}
