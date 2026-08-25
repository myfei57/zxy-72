package audit

import (
	"fmt"

	"github.com/google/uuid"

	"desalplant/internal/store"
)

type Recorder struct {
	store *store.Store
	seq   int
}

func NewRecorder(s *store.Store) *Recorder {
	r := &Recorder{store: s}
	var seq int
	if ok, _ := s.Get("audit_seq", &seq); ok {
		r.seq = seq
	}
	return r
}

func (r *Recorder) Log(kind string, detail string) error {
	r.seq++
	event := Event{ID: uuid.NewString(), Seq: r.seq, Kind: kind, Detail: detail}
	if err := r.store.Put("audit_seq", r.seq); err != nil {
		return err
	}
	key := fmt.Sprintf("event_%06d", r.seq)
	return r.store.Put(key, event)
}
