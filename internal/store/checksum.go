package store

import (
	"crypto/sha256"
	"encoding/hex"
)

func (s *Store) Checksum() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	hash := sha256.New()
	for key, value := range s.data {
		hash.Write([]byte(key))
		hash.Write([]byte{0})
		hash.Write(value)
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func (s *Store) Verify(checksum string) bool {
	return s.Checksum() == checksum
}
