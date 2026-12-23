package affinity

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/governance/vkey"
	"diffractllm/internal/settings"
)

const (
	HeaderOutcome = "X-Diffract-Affinity"
	HeaderSession = "X-Diffract-Session-Id"
	HeaderOptOut  = "X-Diffract-Session-Affinity"
	HeaderTTL     = "X-Diffract-Session-Ttl"

	maxSessionLen = 256
	minTTL        = 60
	maxTTL        = 86_400
)

// sources are read in order; the first valid value is the session.
var sources = [...]string{
	HeaderSession,
	"X-Claude-Code-Session-Id", // Claude Code
	"X-Session-Affinity",       // OpenCode
	"X-Session-Id",             // OpenCode
	"Session-Id",               // Codex CLI
	"Session_id",               // Codex CLI, older builds
	"Thread-Id",                // Codex CLI
	"Conversation_id",          // Codex CLI, older builds
}

type Settings struct {
	Enabled    bool  `json:"session_affinity"`
	TTLSeconds int64 `json:"session_affinity_ttl_seconds"`
}

type Engine struct {
	store Store
	cfg   atomic.Pointer[Settings]
}

func New(store Store, reg *settings.Registry) (*Engine, error) {
	e := &Engine{store: store}
	apply := func(s Settings) error { e.cfg.Store(&s); return nil }
	spec := settings.Spec[Settings]{Fields: []settings.Field[Settings]{
		settings.Live(settings.Bool("session_affinity", func(s *Settings) *bool { return &s.Enabled }), apply),
		settings.Live(settings.Int("session_affinity_ttl_seconds", func(s *Settings) *int64 { return &s.TTLSeconds }, minTTL, maxTTL), apply),
	}}
	h, err := settings.Register(reg, "affinity", spec, Settings{TTLSeconds: 3600})
	if err != nil {
		return nil, err
	}
	if err := apply(h.Running()); err != nil {
		return nil, fmt.Errorf("apply settings: %w", err)
	}
	return e, nil
}

// Resolve returns the session's credential, or nil when the normal pick must choose.
func (e *Engine) Resolve(rctx *reqctx.DiffractLLMContext, vk *vkey.VirtualKey, viable map[kinds.Provider][]*credential.Credential) (chosen *credential.Credential) {
	if e == nil || !e.cfg.Load().Enabled || !rctx.RequestKind.RequiresModel() {
		return nil
	}
	a, hdr := &rctx.Affinity, rctx.Request.Header
	defer func() {
		rctx.SetHeader(HeaderOutcome, string(a.Outcome))
		if a.Session != "" {
			rctx.SetHeader(HeaderSession, a.Session)
		}
	}()

	for i, name := range sources {
		v := hdr.Get(name)
		ok := v != "" && len(v) <= maxSessionLen
		for j := 0; ok && j < len(v); j++ {
			ok = v[j] > 0x20 && v[j] < 0x7f
		}
		if ok {
			a.Session, a.Source = v, name
			break
		}
		// An invalid id in our own header means no session, not the next header.
		if i == 0 && v != "" {
			break
		}
	}
	if a.Session == "" {
		a.Outcome = reqctx.AffinityNone
		return nil
	}
	if v := hdr.Get(HeaderOptOut); v == "0" || strings.EqualFold(v, "off") || strings.EqualFold(v, "false") {
		a.Outcome, a.Reason = reqctx.AffinitySkipped, reqctx.ReasonOptOut
		return nil
	}

	sum := sha256.Sum256([]byte(rctx.VirtualKeyID + "\x00" + rctx.RequestedModel + "\x00" + a.Session))
	a.Key = [16]byte(sum[:16])
	if rctx.RequestedCredentialID != "" {
		a.Outcome = reqctx.AffinityPinned
		return nil
	}

	now := time.Now().Unix()
	b, found := e.store.Get(a.Key, now)
	a.Outcome = reqctx.AffinityNew
	if found && b.CredentialID != "" {
		for _, creds := range viable {
			for _, c := range creds {
				if c.ID == b.CredentialID {
					a.Outcome = reqctx.AffinityHit
					return c
				}
			}
		}
		e.store.Forget(a.Key, "", now)
		a.Outcome, a.Reason = reqctx.AffinityRebound, reqctx.ReasonIneligible
	} else if found {
		a.Outcome, a.Reason = reqctx.AffinityRebound, reqctx.ReasonUpstreamFailure
	}

	// Weighted rendezvous: the highest weight / -ln(u) wins, so every pod makes the same pick.
	top := 0.0
	for provider, creds := range viable {
		share := 1.0
		if cfg := vk.ProviderConfig(provider); cfg != nil && len(viable) > 1 {
			share = float64(cfg.Weight)
		}
		weight := share / float64(len(creds))
		for _, c := range creds {
			if weight <= 0 || c.ID == b.Avoid {
				continue
			}
			h := sha256.Sum256(append(a.Key[:], c.ID...))
			u := (float64(binary.BigEndian.Uint64(h[:8])>>11) + 0.5) / (1 << 53)
			if score := weight / -math.Log(u); score > top {
				chosen, top = c, score
			}
		}
	}
	return chosen
}

func (e *Engine) Name() string { return "affinity" }

// Execute is the post-call hook: a success binds the session, a credential failure moves it.
func (e *Engine) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	a, cred, status := &rctx.Affinity, rctx.SelectedCredential, rctx.UpstreamStatus
	if cred == nil || a.Key == ([16]byte{}) {
		return nil
	}
	now := time.Now().Unix()
	unreachable := rctx.Error != nil &&
		(rctx.Error.Code == errs.CodeUpstreamTimeout || rctx.Error.Code == errs.CodeUpstreamUnavailable)

	switch {
	case rctx.Error == nil && status >= 200 && status < 300:
		ttl := e.cfg.Load().TTLSeconds
		if v := rctx.Request.Header.Get(HeaderTTL); v != "" {
			secs, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				d, _ := time.ParseDuration(v)
				secs = int64(d / time.Second)
			}
			if secs > 0 {
				ttl = min(max(secs, minTTL), maxTTL)
			}
		}
		if !e.store.Claim(a.Key, Binding{CredentialID: cred.ID, Expires: now + ttl}, now) {
			a.Reason = reqctx.ReasonStoreFull
		}
	case rctx.RequestedCredentialID == "" && (unreachable || status == 401 || status == 403 || status == 404 ||
		status == 408 || status == 429 || status >= 500):
		e.store.Forget(a.Key, cred.ID, now)
	}
	return nil
}
