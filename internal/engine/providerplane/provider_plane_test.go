package providerplane

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
)

// Builds a credential that passes Validate(). Each test overrides what it cares
// about through the option funcs.
func cred(id string, provider kinds.Provider, opts ...func(*credential.Credential)) *credential.Credential {
	c := &credential.Credential{
		ID:            id,
		Provider:      provider,
		Name:          id,
		APIKey:        "sk-test",
		Enabled:       true,
		Endpoint:      "https://example.test",
		AllowedModels: []string{"gpt-4o"},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func disabled(c *credential.Credential) { c.Enabled = false }

func expired(c *credential.Credential) {
	past := time.Now().Add(-time.Hour)
	c.ExpiryAt = &past
}

func expiresLater(c *credential.Credential) {
	future := time.Now().Add(time.Hour)
	c.ExpiryAt = &future
}

func noEndpoint(c *credential.Credential) { c.Endpoint = "" }

func allow(models ...string) func(*credential.Credential) {
	return func(c *credential.Credential) { c.AllowedModels = models }
}

func block(models ...string) func(*credential.Credential) {
	return func(c *credential.Credential) { c.BlockedModels = models }
}

// nil rather than an empty slice, so assert.Equal against a nil want works.
func ids(creds []*credential.Credential) []string {
	if len(creds) == 0 {
		return nil
	}
	out := make([]string, 0, len(creds))
	for _, c := range creds {
		out = append(out, c.ID)
	}
	return out
}

const gpt4o = "gpt-4o"

func TestCandidatesFilters(t *testing.T) {
	key := kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: gpt4o}

	tests := []struct {
		name  string
		creds []*credential.Credential
		key   kinds.CatalogKey
		want  []string
	}{
		{
			name:  "valid and allowed is returned",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI)},
			key:   key,
			want:  []string{"a"},
		},
		{
			name:  "disabled is dropped",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, disabled)},
			key:   key,
		},
		{
			name:  "expired is dropped",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, expired)},
			key:   key,
		},
		{
			name:  "future expiry is kept",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, expiresLater)},
			key:   key,
			want:  []string{"a"},
		},
		{
			name:  "model not in allowed list is dropped",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, allow("gpt-4o-mini"))},
			key:   key,
		},
		{
			name:  "wildcard allow matches any model",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, allow("*"))},
			key:   key,
			want:  []string{"a"},
		},
		{
			name:  "blocked model beats wildcard allow",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, allow("*"), block(gpt4o))},
			key:   key,
		},
		{
			name:  "blocked model beats explicit allow",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, allow(gpt4o), block(gpt4o))},
			key:   key,
		},
		{
			name:  "wildcard block drops everything",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI, allow("*"), block("*"))},
			key:   key,
		},
		{
			name:  "other provider is not returned",
			creds: []*credential.Credential{cred("a", kinds.ProviderAnthropic)},
			key:   key,
		},
		{
			name: "only the matching credentials survive, in insertion order",
			creds: []*credential.Credential{
				cred("keep-1", kinds.ProviderOpenAI),
				cred("drop-disabled", kinds.ProviderOpenAI, disabled),
				cred("keep-2", kinds.ProviderOpenAI, allow("*")),
				cred("drop-model", kinds.ProviderOpenAI, allow("claude")),
				cred("drop-provider", kinds.ProviderAnthropic),
			},
			key:  key,
			want: []string{"keep-1", "keep-2"},
		},
		{
			name:  "unknown provider returns nothing",
			creds: []*credential.Credential{cred("a", kinds.ProviderOpenAI)},
			key:   kinds.CatalogKey{Provider: kinds.ProviderCohere, ModelName: gpt4o},
		},
		{
			name: "empty model name (a call on a stored response) matches every valid credential",
			creds: []*credential.Credential{
				cred("a", kinds.ProviderOpenAI, allow("gpt-4o-mini")),
				cred("drop-disabled", kinds.ProviderOpenAI, disabled),
				cred("b", kinds.ProviderOpenAI, block("*")),
			},
			key:  kinds.CatalogKey{Provider: kinds.ProviderOpenAI},
			want: []string{"a", "b"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plane := NewProviderPlane(tc.creds)
			assert.Equal(t, tc.want, ids(plane.Candidates(tc.key)))
		})
	}
}

// Credentials is the raw bucket. It deliberately does not apply CheckValidity,
// which is why it cannot stand in for a "usable credentials" count.
func TestCredentialsDoesNotFilter(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("valid", kinds.ProviderOpenAI),
		cred("disabled", kinds.ProviderOpenAI, disabled),
		cred("expired", kinds.ProviderOpenAI, expired),
		cred("other-model", kinds.ProviderOpenAI, allow("claude")),
	})

	assert.Equal(t,
		[]string{"valid", "disabled", "expired", "other-model"},
		ids(plane.Credentials(kinds.ProviderOpenAI)),
		"Credentials must return the raw bucket")

	assert.Len(t, plane.Candidates(kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: gpt4o}), 1,
		"Candidates must filter where Credentials does not")
}

func TestCredentialsUnknownProvider(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})
	assert.Empty(t, plane.Credentials(kinds.ProviderCohere))
}

func TestEmptyPlane(t *testing.T) {
	plane := NewProviderPlane(nil)

	assert.Empty(t, plane.Candidates(kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: gpt4o}))
	assert.Empty(t, plane.Credentials(kinds.ProviderOpenAI))
}

func TestUpsertCredentialAdds(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	require.NoError(t, plane.UpsertCredential(cred("b", kinds.ProviderOpenAI)))
	assert.Equal(t, []string{"a", "b"}, ids(plane.Credentials(kinds.ProviderOpenAI)))
}

func TestUpsertCredentialReplacesByID(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderOpenAI),
	})

	updated := cred("a", kinds.ProviderOpenAI, allow("claude"))
	require.NoError(t, plane.UpsertCredential(updated))

	got := plane.Credentials(kinds.ProviderOpenAI)
	require.Equal(t, []string{"a", "b"}, ids(got), "replace must not reorder or duplicate")
	assert.Same(t, updated, got[0], "slot a must hold the replacement")
}

func TestUpsertCredentialRejectsInvalid(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	err := plane.UpsertCredential(cred("b", kinds.ProviderOpenAI, noEndpoint))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "endpoint")

	assert.Equal(t, []string{"a"}, ids(plane.Credentials(kinds.ProviderOpenAI)),
		"a rejected upsert must not publish")
}

// The plane is read lock-free through an atomic pointer, so a writer must
// publish a new snapshot rather than mutate the one readers already hold.
func TestUpsertDoesNotMutatePublishedSnapshot(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	held := plane.Credentials(kinds.ProviderOpenAI)
	require.Len(t, held, 1)

	require.NoError(t, plane.UpsertCredential(cred("b", kinds.ProviderOpenAI)))

	assert.Equal(t, []string{"a"}, ids(held), "the slice a reader already held must not change")
	assert.Len(t, plane.Credentials(kinds.ProviderOpenAI), 2)
}

// Holding the slice is not enough: a writer builds a fresh slice either way.
// The map itself has to be cloned, so read the old snapshot's map entry.
func TestUpsertClonesTheMap(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})
	old := plane.credSnapshot.Load()

	require.NoError(t, plane.UpsertCredential(cred("b", kinds.ProviderOpenAI)))

	assert.Equal(t, []string{"a"}, ids(old.providerCredentials[kinds.ProviderOpenAI]),
		"the previous snapshot's map entry must not change")
	assert.NotSame(t, old, plane.credSnapshot.Load(), "a new snapshot must be published")
}

func TestRemoveClonesTheMap(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderOpenAI),
	})
	old := plane.credSnapshot.Load()

	require.NoError(t, plane.RemoveCredential(kinds.ProviderOpenAI, "a"))

	assert.Equal(t, []string{"a", "b"}, ids(old.providerCredentials[kinds.ProviderOpenAI]),
		"the previous snapshot's map entry must not change")
}

func TestUpsertCredentialNewProvider(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	require.NoError(t, plane.UpsertCredential(cred("b", kinds.ProviderAnthropic)))

	assert.Equal(t, []string{"a"}, ids(plane.Credentials(kinds.ProviderOpenAI)))
	assert.Equal(t, []string{"b"}, ids(plane.Credentials(kinds.ProviderAnthropic)))
}

func TestRemoveCredential(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderOpenAI),
	})

	require.NoError(t, plane.RemoveCredential(kinds.ProviderOpenAI, "a"))
	assert.Equal(t, []string{"b"}, ids(plane.Credentials(kinds.ProviderOpenAI)))
}

func TestRemoveCredentialMissing(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	require.ErrorIs(t, plane.RemoveCredential(kinds.ProviderOpenAI, "nope"), ErrNoCredential)
	assert.Equal(t, []string{"a"}, ids(plane.Credentials(kinds.ProviderOpenAI)),
		"a failed remove must change nothing")
}

func TestRemoveCredentialUnknownProvider(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	assert.ErrorIs(t, plane.RemoveCredential(kinds.ProviderCohere, "a"), ErrNoCredential)
}

// Removing the last credential drops the bucket instead of leaving an empty
// slice behind.
func TestRemoveLastCredentialDropsBucket(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	require.NoError(t, plane.RemoveCredential(kinds.ProviderOpenAI, "a"))

	assert.NotContains(t, plane.credSnapshot.Load().providerCredentials, kinds.ProviderOpenAI,
		"the map key must be deleted once the bucket is empty")
}

func TestRemoveDoesNotMutatePublishedSnapshot(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderOpenAI),
	})

	held := plane.Credentials(kinds.ProviderOpenAI)
	require.NoError(t, plane.RemoveCredential(kinds.ProviderOpenAI, "a"))

	assert.Equal(t, []string{"a", "b"}, ids(held))
}

// Replace is a wholesale swap, not a merge: a provider absent from the argument
// loses every credential it had.
func TestReplaceIsWholesale(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderAnthropic),
	})

	plane.Replace([]*credential.Credential{cred("c", kinds.ProviderOpenAI)})

	assert.Equal(t, []string{"c"}, ids(plane.Credentials(kinds.ProviderOpenAI)))
	assert.Empty(t, plane.Credentials(kinds.ProviderAnthropic), "Replace drops absent providers")
}

func TestReplaceWithNothingEmptiesThePlane(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{cred("a", kinds.ProviderOpenAI)})

	plane.Replace(nil)

	assert.Empty(t, plane.Credentials(kinds.ProviderOpenAI))
}

// Replace does not call Validate, unlike UpsertCredential. It is the boot and
// resync path, and the store is the thing that validated those rows.
func TestReplaceSkipsValidation(t *testing.T) {
	plane := NewProviderPlane(nil)

	plane.Replace([]*credential.Credential{cred("a", kinds.ProviderOpenAI, noEndpoint)})

	assert.Equal(t, []string{"a"}, ids(plane.Credentials(kinds.ProviderOpenAI)))
}

// Len counts credentials across every provider. Readiness uses it, so an empty
// plane must report zero rather than being indistinguishable from an unloaded
// one.
func TestLen(t *testing.T) {
	assert.Zero(t, (&ProviderPlane{}).Len(), "an unloaded plane is empty")
	assert.Zero(t, NewProviderPlane(nil).Len())

	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI),
		cred("b", kinds.ProviderOpenAI),
		cred("c", kinds.ProviderAzure),
	})
	assert.Equal(t, 3, plane.Len(), "every provider's bucket counts")

	require.NoError(t, plane.RemoveCredential(kinds.ProviderAzure, "c"))
	assert.Equal(t, 2, plane.Len())

	plane.Replace(nil)
	assert.Zero(t, plane.Len())
}

// Len does not filter on validity, same as Credentials. Readiness asks "is
// anything configured", not "is anything usable right now".
func TestLenCountsDisabledCredentials(t *testing.T) {
	plane := NewProviderPlane([]*credential.Credential{
		cred("a", kinds.ProviderOpenAI, disabled),
		cred("b", kinds.ProviderOpenAI, expired),
	})
	assert.Equal(t, 2, plane.Len())
}
