package reqctx

import (
	"context"
	"net/http"
	"sync"

	"diffractllm/internal/core/kinds"
)

type DiffractLLMContextPool struct {
	pool sync.Pool
}

func NewDiffractLLMContextPool() *DiffractLLMContextPool {
	return &DiffractLLMContextPool{
		pool: sync.Pool{
			New: func() any {
				return &DiffractLLMContext{
					metadata: make(map[kinds.DiffractLLMContextKey]any, 4),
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
