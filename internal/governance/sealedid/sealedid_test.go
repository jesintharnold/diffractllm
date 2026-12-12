package sealedid

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	secret = []byte("12345678901234567890123456789012")
	live   = Ref{
		ObjectID:     "resp_68af4030592c81938ec0a5fbab4a3e9f05438e46b5f69a3b",
		CredentialID: "01a2285b-5aef-7a10-83f1-83eae0415a13",
		VirtualKeyID: "01a2285d-810a-7e90-bdb3-f44562eec350",
	}
)

func TestSealOpen(t *testing.T) {
	s, err := New(secret)
	require.NoError(t, err)

	for name, ref := range map[string]Ref{
		"live ids":                  live,
		"names, not uuids":          {ObjectID: "resp_1", CredentialID: "cred-a", VirtualKeyID: "vk-resp"},
		"upper-case hex stays text": {ObjectID: "resp_ABCD", CredentialID: strings.ToUpper(live.CredentialID)},
		"odd-length hex":            {ObjectID: "resp_abc"},
		"another prefix":            {ObjectID: "chatcmpl-12"},
		"empty":                     {},
	} {
		id := s.Seal(Response, ref)
		assert.True(t, strings.HasPrefix(id, "resp_dx1"), name)
		got, err := s.Open(Response, id)
		require.NoError(t, err, name)
		assert.Equal(t, ref, got, name)
	}
}

func TestSealedIDIsShort(t *testing.T) {
	s, err := New(secret)
	require.NoError(t, err)
	id := s.Seal(Response, live)
	assert.LessOrEqual(t, len(id), 144, id)
	assert.NotContains(t, id, "/")
	assert.NotEqual(t, id, s.Seal(Response, live), "a fresh nonce each time")
}

func TestOpenRefuses(t *testing.T) {
	s, err := New(secret)
	require.NoError(t, err)
	id := s.Seal(Response, live)

	_, err = s.Open(Response, live.ObjectID)
	assert.ErrorIs(t, err, ErrNotSealed)

	_, err = s.Open("conv_", "conv_"+strings.TrimPrefix(id, Response))
	assert.ErrorIs(t, err, ErrInvalid, "another family")

	b := []byte(id)
	b[len(b)-5] ^= 1
	_, err = s.Open(Response, string(b))
	assert.ErrorIs(t, err, ErrInvalid, "changed")

	other, err := New([]byte("abcdefghijabcdefghijabcdefghij12"))
	require.NoError(t, err)
	_, err = other.Open(Response, id)
	assert.ErrorIs(t, err, ErrInvalid, "another secret")

	_, err = s.Open(Response, "resp_dx1!!")
	assert.ErrorIs(t, err, ErrInvalid, "not base64")

	_, err = New([]byte("short"))
	assert.Error(t, err)
}

func BenchmarkSeal(b *testing.B) {
	s, _ := New(secret)
	b.ReportAllocs()
	for b.Loop() {
		_ = s.Seal(Response, live)
	}
}

func BenchmarkOpen(b *testing.B) {
	s, _ := New(secret)
	id := s.Seal(Response, live)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = s.Open(Response, id)
	}
}
