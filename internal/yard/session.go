package yard

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

// CloneSession returns an independent deep copy of s.
// n must be copied: the clone forks the live sequence, it does not restart it.
// Dropping n resets the clone to zero while the source counter keeps rolling,
// so the forked session is misaligned with the source and cross-request
// transfer ordering diverges. The read of label and n happens under the same
// lock so the snapshot is consistent.
func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &LiveSession{label: s.label, n: s.n}
}
