package reqctx

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/bytedance/sonic"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
	"diffractllm/internal/governance/vkey"
)

type DiffractLLMContext struct {
	ctx         context.Context
	Request     *http.Request
	RequestID   string
	BodyBytes   []byte
	SDKProvider kinds.Provider
	Modelkey    kinds.CatalogKey
	RequestKind kinds.RequestKind
	Writer      http.ResponseWriter
	metadata    map[kinds.DiffractLLMContextKey]any
	aborted     atomic.Bool
	HookLog     HookLog

	// === GOVERNANCE FIELDS ===
	ClientID         string
	BudgetRef        string
	VirtualKeyID     string
	VirtualKeyPolicy *vkey.VirtualKey
	AuthFrozen       bool

	// === LOAD BALANCER ====
	RequestedProvider     kinds.Provider
	RequestedModel        string
	RequestedCredentialID string // from HeaderCredentialID; pins the credential, no fallback
	SelectedCredential    *credential.Credential
	Affinity              Affinity

	// === PROXY OUTCOME FIELDS ===
	UpstreamStatus   int // last HTTP status the provider returned, retries included
	UpstreamAttempts int
	TTFB             time.Duration
	UpstreamModel    string

	// === RESPONSE OUTCOME FIELDS ===
	RequestCompleted bool
	ResponseStatus   int
	ResponseBytes    int
	ResponseBody     []byte // the JSON answer; a stream's is joined only when metrics keeps every answer
	Error            *errs.DiffractLLMError

	Usage           *kinds.Usage
	ToolInvocations []kinds.ToolInvocation

	Cost          float64
	Pricing       *catalog.Pricing
	StreamChunks  int32
	StreamAborted bool
	FinishReason  kinds.FinishReason // why the model stopped, streamed or not
	StartedAt     time.Time
	Marks         [NumStages]time.Duration // 0: the stage did not finish
}

// Mark records the end of a stage. The Windows clock moves in steps of about 0.5 ms, so a quick stage can
// read as 0; it is kept as 1 ns, because 0 means that the stage did not finish.
func (rc *DiffractLLMContext) Mark(s Stage) { rc.Marks[s] = max(time.Since(rc.StartedAt), 1) }

const HeaderCredentialID = "x-diffract-credential-id"

type UpstreamHeader struct {
	Name string
	Key  kinds.DiffractLLMContextKey
}

var UpstreamHeaders = []UpstreamHeader{
	{"x-request-id", "upstream.x-request-id"},
	{"apim-request-id", "upstream.apim-request-id"}, // Azure
	{"openai-processing-ms", "upstream.openai-processing-ms"},
	{"x-ratelimit-remaining-requests", "upstream.x-ratelimit-remaining-requests"},
	{"x-ratelimit-remaining-tokens", "upstream.x-ratelimit-remaining-tokens"},
	{"x-ratelimit-reset-requests", "upstream.x-ratelimit-reset-requests"},
	{"retry-after", "upstream.retry-after"},
}

func (rc *DiffractLLMContext) Context() context.Context { return rc.ctx }
func (rc *DiffractLLMContext) IsAborted() bool          { return rc.aborted.Load() }
func (rc *DiffractLLMContext) Set(key kinds.DiffractLLMContextKey, value any) error {
	if _, exists := rc.metadata[key]; exists {
		return fmt.Errorf("key '%s' already exists in context", key)
	}
	rc.metadata[key] = value
	return nil
}

func (rc *DiffractLLMContext) Get(key kinds.DiffractLLMContextKey) (any, bool) {
	val, ok := rc.metadata[key]
	return val, ok
}

func (rc *DiffractLLMContext) Overwrite(key kinds.DiffractLLMContextKey, value any) {
	rc.metadata[key] = value
}

func (rc *DiffractLLMContext) Write(p []byte) (int, error) {
	n, err := rc.Writer.Write(p)
	rc.ResponseBytes += n
	return n, err
}
func (rc *DiffractLLMContext) SetHeader(key, value string) {
	rc.Writer.Header().Set(key, value)
}
func (rc *DiffractLLMContext) Flush() {
	if f, ok := rc.Writer.(http.Flusher); ok {
		f.Flush()
	}
}
func (rc *DiffractLLMContext) JSON(code int, obj any) {

	data, err := sonic.Marshal(obj)
	if err != nil {
		return
	}
	rc.ResponseBody = data

	rc.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	rc.Writer.WriteHeader(code)
	rc.Write(data)
	rc.aborted.Store(true)
}

// WriteSSE writes the frame parts into net/http's buffered writer; Flush sends them together.
func (rc *DiffractLLMContext) WriteSSE(event string, body []byte) error {
	if event != "" {
		if err := rc.writeString("event: "); err != nil {
			return err
		}
		if err := rc.writeString(event); err != nil {
			return err
		}
		if err := rc.writeString("\n"); err != nil {
			return err
		}
	}
	if err := rc.writeString("data: "); err != nil {
		return err
	}
	if _, err := rc.Write(body); err != nil {
		return err
	}
	if err := rc.writeString("\n\n"); err != nil {
		return err
	}
	rc.Flush()
	return nil
}

func (rc *DiffractLLMContext) writeString(s string) error {
	n, err := io.WriteString(rc.Writer, s)
	rc.ResponseBytes += n
	return err
}

func (rc *DiffractLLMContext) WriteData(code int, contentType string, data []byte) {
	rc.Writer.Header().Set("Content-Type", contentType)
	rc.Writer.WriteHeader(code)
	rc.Write(data)
}

func (rc *DiffractLLMContext) Abort() {
	rc.aborted.Store(true)
}

func (rc *DiffractLLMContext) reset() {
	rc.ctx = nil
	rc.Request = nil
	rc.RequestID = ""
	rc.BodyBytes = nil
	rc.SDKProvider = ""
	rc.Modelkey = kinds.CatalogKey{}
	rc.RequestKind = ""
	rc.Writer = nil
	rc.aborted.Store(false)

	// === GOVERNANCE ===
	rc.ClientID = ""
	rc.BudgetRef = ""
	rc.VirtualKeyID = ""
	rc.VirtualKeyPolicy = nil
	rc.RequestedProvider = ""
	rc.RequestedModel = ""
	rc.RequestedCredentialID = ""
	rc.SelectedCredential = nil
	rc.Affinity = Affinity{}

	rc.AuthFrozen = false
	rc.UpstreamStatus = 0
	rc.UpstreamAttempts = 0
	rc.TTFB = 0
	rc.UpstreamModel = ""

	rc.RequestCompleted = false
	rc.ResponseStatus = 0
	rc.ResponseBytes = 0
	rc.ResponseBody = nil
	rc.Error = nil
	rc.Usage = nil
	rc.ToolInvocations = nil
	rc.Cost = 0
	rc.Pricing = nil
	rc.StreamChunks = 0
	rc.FinishReason = ""
	rc.StreamAborted = false
	rc.StartedAt = time.Time{}
	rc.Marks = [NumStages]time.Duration{}

	rc.HookLog.reset()
	for k := range rc.metadata {
		delete(rc.metadata, k)
	}
}

// RecordToolInvocation upserts by ResponseID and ItemID: a stream sends each call twice (added, then done).
// The provider runs its own tools between the two, so that is their time.
func (rc *DiffractLLMContext) RecordToolInvocation(inv kinds.ToolInvocation) {
	now := max(time.Since(rc.StartedAt).Microseconds(), 1) // a StartUS of 0 means no start
	if inv.Executor == kinds.ToolExecutorProvider {
		inv.StartUS = now
	}
	if inv.ItemID != "" {
		for i := range rc.ToolInvocations {
			if rc.ToolInvocations[i].ItemID == inv.ItemID && rc.ToolInvocations[i].ResponseID == inv.ResponseID {
				if start := rc.ToolInvocations[i].StartUS; start > 0 {
					inv.StartUS, inv.DurationUS = start, max(now-start, 1)
				}
				rc.ToolInvocations[i] = inv
				return
			}
		}
	}
	rc.ToolInvocations = append(rc.ToolInvocations, inv)
}
