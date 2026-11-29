package providerplane

import (
	"errors"
	"maps"
	"sync"
	"sync/atomic"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
)

var ErrNoCredential = errors.New("providerplane: no credential serves this model")

type snapshot struct {
	providerCredentials map[kinds.Provider][]*credential.Credential
}

func buildCredSnapshot(credentials []*credential.Credential) *snapshot {
	tempSnap := snapshot{
		providerCredentials: make(map[kinds.Provider][]*credential.Credential),
	}

	for _, cred := range credentials {
		tempSnap.providerCredentials[cred.Provider] = append(tempSnap.providerCredentials[cred.Provider], cred)
	}
	return &tempSnap
}

type ProviderPlane struct {
	credSnapshot atomic.Pointer[snapshot]
	mu           sync.Mutex
}

func NewProviderPlane(cred []*credential.Credential) *ProviderPlane {
	temp := ProviderPlane{}
	tempsnapshot := buildCredSnapshot(cred)
	temp.credSnapshot.Store(tempsnapshot)
	return &temp
}

func (plane *ProviderPlane) Candidates(key kinds.CatalogKey) []*credential.Credential {
	snap := plane.credSnapshot.Load()
	if snap == nil {
		return nil
	}
	bucket := snap.providerCredentials[key.Provider]
	candidates := make([]*credential.Credential, 0, len(bucket))
	// An empty model is a call on a stored response, which has no model: every valid credential qualifies.
	// Resolve rejects an empty model for every other kind before it asks.
	for _, cred := range bucket {
		if cred.CheckValidity() && (key.ModelName == "" || cred.CheckModel(key.ModelName)) {
			candidates = append(candidates, cred)
		}
	}
	return candidates
}

func (plane *ProviderPlane) Credentials(provider kinds.Provider) []*credential.Credential {
	snap := plane.credSnapshot.Load()
	if snap == nil {
		return nil
	}
	return snap.providerCredentials[provider]
}

func (plane *ProviderPlane) clone() *snapshot {
	old := plane.credSnapshot.Load()
	if old == nil {
		return &snapshot{
			providerCredentials: make(map[kinds.Provider][]*credential.Credential),
		}
	}
	return &snapshot{
		providerCredentials: maps.Clone(old.providerCredentials),
	}
}

func (plane *ProviderPlane) UpsertCredential(cred *credential.Credential) error {
	if err := cred.Validate(); err != nil {
		return err
	}

	plane.mu.Lock()
	defer plane.mu.Unlock()

	next := plane.clone()
	bucket := next.providerCredentials[cred.Provider]

	replaced := make([]*credential.Credential, 0, len(bucket)+1)
	found := false
	for _, existing := range bucket {
		if existing.ID == cred.ID {
			replaced = append(replaced, cred)
			found = true
			continue
		}
		replaced = append(replaced, existing)
	}

	if !found {
		replaced = append(replaced, cred)
	}

	next.providerCredentials[cred.Provider] = replaced
	plane.credSnapshot.Store(next)
	return nil
}

func (plane *ProviderPlane) RemoveCredential(provider kinds.Provider, id string) error {
	plane.mu.Lock()
	defer plane.mu.Unlock()

	next := plane.clone()
	bucket := next.providerCredentials[provider]

	kept := make([]*credential.Credential, 0, len(bucket))
	for _, existing := range bucket {
		if existing.ID != id {
			kept = append(kept, existing)
		}
	}

	if len(kept) == len(bucket) {
		return ErrNoCredential
	}

	if len(kept) == 0 {
		delete(next.providerCredentials, provider)
	} else {
		next.providerCredentials[provider] = kept
	}
	plane.credSnapshot.Store(next)
	return nil
}

func (plane *ProviderPlane) Replace(credentials []*credential.Credential) {
	plane.mu.Lock()
	defer plane.mu.Unlock()
	plane.credSnapshot.Store(buildCredSnapshot(credentials))
}

func (plane *ProviderPlane) Len() int {
	snap := plane.credSnapshot.Load()
	if snap == nil {
		return 0
	}
	n := 0
	for _, bucket := range snap.providerCredentials {
		n += len(bucket)
	}
	return n
}
