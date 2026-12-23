package affinity

import "sync"

const (
	maxBindings = 100_000
	avoidFor    = 60 // seconds
)

// Binding is a session's credential; with no CredentialID it is a tombstone that names the one to Avoid.
type Binding struct {
	CredentialID string
	Avoid        string
	Expires      int64
}

// Store holds the bindings; Memory is the single-pod store.
type Store interface {
	Get(k [16]byte, now int64) (Binding, bool)
	Claim(k [16]byte, b Binding, now int64) bool
	Forget(k [16]byte, failed string, now int64)
}

type Memory struct {
	mu sync.RWMutex
	m  map[[16]byte]Binding
}

func NewMemory() *Memory { return &Memory{m: map[[16]byte]Binding{}} }

func (s *Memory) Get(k [16]byte, now int64) (Binding, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.m[k]
	if !ok || b.Expires <= now {
		return Binding{}, false
	}
	return b, true
}

// Claim binds or extends; it keeps another live binding, and returns false only when the table is full.
func (s *Memory) Claim(k [16]byte, b Binding, now int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.m[k]
	if ok && cur.Expires > now && cur.CredentialID != b.CredentialID &&
		(cur.CredentialID != "" || cur.Avoid == b.CredentialID) {
		return true
	}
	if !ok && len(s.m) >= maxBindings {
		for key, old := range s.m {
			if old.Expires <= now {
				delete(s.m, key)
			}
		}
		if len(s.m) >= maxBindings {
			return false
		}
	}
	s.m[k] = b
	return true
}

// Forget drops the binding; a failed credential leaves a tombstone for avoidFor seconds.
func (s *Memory) Forget(k [16]byte, failed string, now int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if failed == "" {
		delete(s.m, k)
		return
	}
	s.m[k] = Binding{Avoid: failed, Expires: now + avoidFor}
}
