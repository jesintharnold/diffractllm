package sealedid

import (
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/chacha20poly1305"
)

const Response = "resp_"
const marker = "dx1"
const headerSize = 1 + chacha20poly1305.NonceSizeX

const (
	fieldRaw byte = iota
	fieldUUID
	fieldFamilyHex
)

var (
	ErrNotSealed = errors.New("sealedid: not a sealed id")
	ErrInvalid   = errors.New("sealedid: the id is damaged or was sealed with another key")
)

type Ref struct {
	ObjectID     string // the provider's own id
	CredentialID string
	VirtualKeyID string
}

type Sealer struct {
	aead  cipher.AEAD
	keyID byte
}

func New(secret []byte) (*Sealer, error) {
	if len(secret) < 16 {
		return nil, errors.New("sealedid: the gateway secret must be at least 16 bytes")
	}
	key, err := hkdf.Key(sha256.New, secret, nil, "diffractllm sealed object id v1", chacha20poly1305.KeySize)
	if err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(key)
	return &Sealer{aead: aead, keyID: sum[0]}, nil
}

func isSealed(family, id string) bool { return strings.HasPrefix(id, family+marker) }

func (s *Sealer) Seal(family string, r Ref) string {
	plain := make([]byte, 0, 64)
	plain = appendField(plain, family, r.ObjectID)
	plain = appendField(plain, "", r.CredentialID)
	plain = appendField(plain, "", r.VirtualKeyID)

	out := make([]byte, headerSize, headerSize+len(plain)+s.aead.Overhead())
	out[0] = s.keyID
	nonce := out[1:headerSize]
	_, _ = rand.Read(nonce) // never fails since Go 1.24
	out = s.aead.Seal(out, nonce, plain, []byte(family))
	return family + marker + base64.RawURLEncoding.EncodeToString(out)
}

func (s *Sealer) Open(family, id string) (Ref, error) {
	if !isSealed(family, id) {
		return Ref{}, ErrNotSealed
	}
	raw, err := base64.RawURLEncoding.DecodeString(id[len(family)+len(marker):])
	if err != nil || len(raw) < headerSize+s.aead.Overhead() || raw[0] != s.keyID {
		return Ref{}, ErrInvalid
	}
	plain, err := s.aead.Open(nil, raw[1:headerSize], raw[headerSize:], []byte(family))
	if err != nil {
		return Ref{}, ErrInvalid
	}
	var r Ref
	var ok bool
	if r.ObjectID, plain, ok = readField(plain, family); !ok {
		return Ref{}, ErrInvalid
	}
	if r.CredentialID, plain, ok = readField(plain, ""); !ok {
		return Ref{}, ErrInvalid
	}
	if r.VirtualKeyID, plain, ok = readField(plain, ""); !ok || len(plain) != 0 {
		return Ref{}, ErrInvalid
	}
	return r, nil
}

func appendField(b []byte, family, v string) []byte {
	if u, err := uuid.Parse(v); err == nil && u.String() == v {
		return append(append(b, fieldUUID), u[:]...)
	}
	if family != "" && strings.HasPrefix(v, family) {
		if h := v[len(family):]; h != "" && isLowerHex(h) {
			b = append(b, fieldFamilyHex)
			b = binary.AppendUvarint(b, uint64(len(h)/2))
			b, _ = hex.AppendDecode(b, []byte(h)) // isLowerHex checked it
			return b
		}
	}
	b = append(b, fieldRaw)
	b = binary.AppendUvarint(b, uint64(len(v)))
	return append(b, v...)
}

func readField(b []byte, family string) (string, []byte, bool) {
	if len(b) == 0 {
		return "", nil, false
	}
	kind, b := b[0], b[1:]
	if kind == fieldUUID {
		if len(b) < 16 {
			return "", nil, false
		}
		return uuid.UUID(b[:16]).String(), b[16:], true
	}
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)-k) {
		return "", nil, false
	}
	v, rest := b[k:k+int(n)], b[k+int(n):]
	switch kind {
	case fieldRaw:
		return string(v), rest, true
	case fieldFamilyHex:
		return family + hex.EncodeToString(v), rest, true
	}
	return "", nil, false
}

func isLowerHex(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
