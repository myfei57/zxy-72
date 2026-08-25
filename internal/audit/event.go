package audit

type Event struct {
	ID     string `json:"id"`
	Seq    int    `json:"seq"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}
