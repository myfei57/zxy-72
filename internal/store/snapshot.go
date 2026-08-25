package store

type Snapshot struct {
	Version int                 `json:"version"`
	Entries map[string]RawValue `json:"entries"`
}

type RawValue struct {
	Kind string `json:"kind"`
	Data string `json:"data"`
}

func (s *Store) Snapshot() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := Snapshot{Version: 1, Entries: map[string]RawValue{}}
	for key, value := range s.data {
		snap.Entries[key] = RawValue{Kind: "json", Data: string(value)}
	}
	return snap, nil
}
