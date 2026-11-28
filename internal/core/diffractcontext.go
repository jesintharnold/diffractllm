package core

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bytedance/sonic"
)

type DiffractLLMContext struct {
	ctx         context.Context
	Request     *http.Request
	RequestID   string
	BodyBytes   []byte
	SDKProvider Provider
	Modelkey    CatalogKey
	RequestKind RequestKind
	Writer      http.ResponseWriter
	metadata    map[DiffractLLMContextKey]any
	aborted     atomic.Bool
	HookLog     HookLog

	// === GOVERNANCE FIELDS ===
	ClientID         string
	BudgetRef        string
	VirtualKeyID     string
	VirtualKeyPolicy *VirtualKey
	AuthFrozen       bool

	// === LOAD BALANCER ====
	RequestedProvider     Provider
	RequestedModel        string
	RequestedCredentialID string // from HeaderCredentialID; pins the credential, no fallback
	SelectedCredential    *Credential

	// === PROXY OUTCOME FIELDS ===
	UpstreamStatus   int // last HTTP status the provider returned, retries included
	UpstreamAttempts int
	TTFB             time.Duration
	UpstreamModel    string

	// === RESPONSE OUTCOME FIELDS ===
	RequestCompleted bool
	ResponseStatus   int
	ResponseBytes    int
	ResponseBody     []byte // the JSON body sent to the client; nil for streams
	Error            *DiffractLLMError

	Usage           *Usage
	ToolInvocations []ToolInvocation

	Cost               float64
	Pricing            *Pricing
	StreamChunks       int32
	StreamFinishReason FinishReason
	StreamAborted      bool
	StartedAt          time.Time
	Marks              [NumStages]time.Duration
}

type Stage uint8

const (
	StageAuth Stage = iota
	StageReadBody
	StageParse
	StageAdmission  // pre-call hooks: model access, budget
	StageRouting    // credential, price and provider picked
	StageUpstream   // provider response headers arrived
	StageFirstToken // first stream chunk sent to the client
	NumStages
)

var StageNames = [NumStages]string{"auth", "read_body", "parse", "admission", "routing", "upstream", "first_token"}

func (rc *DiffractLLMContext) Mark(s Stage) { rc.Marks[s] = time.Since(rc.StartedAt) }

const HeaderCredentialID = "x-diffract-credential-id"

type UpstreamHeader struct {
	Name string
	Key  DiffractLLMContextKey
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
func (rc *DiffractLLMContext) Set(key DiffractLLMContextKey, value any) error {
	if _, exists := rc.metadata[key]; exists {
		return fmt.Errorf("key '%s' already exists in context", key)
	}
	rc.metadata[key] = value
	return nil
}

func (rc *DiffractLLMContext) Get(key DiffractLLMContextKey) (any, bool) {
	val, ok := rc.metadata[key]
	return val, ok
}

func (rc *DiffractLLMContext) Overwrite(key DiffractLLMContextKey, value any) {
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
	rc.Modelkey = CatalogKey{}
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
	rc.StreamFinishReason = ""
	rc.StreamAborted = false
	rc.StartedAt = time.Time{}
	rc.Marks = [NumStages]time.Duration{}

	rc.HookLog.reset()
	for k := range rc.metadata {
		delete(rc.metadata, k)
	}
}

type DiffractLLMContextPool struct {
	pool sync.Pool
}

func NewDiffractLLMContextPool() *DiffractLLMContextPool {
	return &DiffractLLMContextPool{
		pool: sync.Pool{
			New: func() any {
				return &DiffractLLMContext{
					metadata: make(map[DiffractLLMContextKey]any, 4),
				}
			},
		},
	}
}

func (p *DiffractLLMContextPool) Acquire(ctx context.Context, req *http.Request, w http.ResponseWriter) *DiffractLLMContext {
	rc := p.pool.Get().(*DiffractLLMContext)
	rc.ctx = ctx
	rc.Request = req
	rc.Writer = w
	return rc
}

func (p *DiffractLLMContextPool) Release(rc *DiffractLLMContext) {
	rc.reset()
	p.pool.Put(rc)
}
