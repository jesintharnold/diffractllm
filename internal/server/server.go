package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/engine/metrics"
	"diffractllm/internal/engine/providerplane"
	"diffractllm/internal/engine/selection"
	"diffractllm/internal/governance"
	govhooks "diffractllm/internal/governance/hooks"
	"diffractllm/internal/governance/sealedid"
	"diffractllm/internal/logging"
	"diffractllm/internal/providers"
	"diffractllm/internal/settings"
	"diffractllm/internal/storage/sqlstore"
	"diffractllm/internal/transport"
)

type DiffractLLMServer struct {
	httpServer *http.Server
	logger     *zap.Logger

	CtxPool *reqctx.DiffractLLMContextPool

	isReady   atomic.Bool
	config    *config.ServerConfig
	startOnce sync.Once
	serveErr  chan error

	baseCtx    context.Context
	cancelBase context.CancelFunc

	HookEngine       *hooks.HookEngine
	governance       *governance.Governance
	selectionEngine  *selection.SelectionEngine
	CredentialPlane  *providerplane.ProviderPlane
	ModelCatalog     *catalog.ModelCatalog
	ProviderRegistry *providers.ProviderInstance
	Transport        *transport.DiffractLLMTransport

	dbStore *sqlstore.Store
	metrics *metrics.MetricsEngine

	logWarnedUnpriced sync.Map // models already warned about; the operator chose $0 on purpose

	settings *settings.Registry

	responseIDs responseIDPolicy
}

func (ds *DiffractLLMServer) SetSettings(r *settings.Registry) { ds.settings = r }

func (ds *DiffractLLMServer) SetResponseIDPolicy(sealer *sealedid.Sealer, gs governance.Settings) {
	ds.responseIDs = responseIDPolicy{sealer: sealer, allowUnmanaged: gs.AllowUnmanagedResponseIDs}
}

const readTimeout = 60 * time.Second

func NewDiffractLLMServer(config *config.ServerConfig, gov *governance.Governance, selectionEngine *selection.SelectionEngine, credentialPlane *providerplane.ProviderPlane, catalog *catalog.ModelCatalog,
	registry *providers.ProviderInstance, transport *transport.DiffractLLMTransport, store *sqlstore.Store) *DiffractLLMServer {
	hookEngine := hooks.NewHookEngine(logging.For("hooks"))
	govhooks.RegisterHooks(hookEngine, gov, catalog)
	return &DiffractLLMServer{
		logger:           logging.For("server"),
		CtxPool:          reqctx.NewDiffractLLMContextPool(),
		config:           config,
		serveErr:         make(chan error, 1),
		HookEngine:       hookEngine,
		governance:       gov,
		selectionEngine:  selectionEngine,
		CredentialPlane:  credentialPlane,
		ModelCatalog:     catalog,
		ProviderRegistry: registry,
		Transport:        transport,
		dbStore:          store,
	}
}

func (ds *DiffractLLMServer) Start() error {
	var serverErr error
	ds.startOnce.Do(func() {
		handler, err := ds.routeHandlers()
		if err != nil {
			serverErr = err
			return
		}

		ds.baseCtx, ds.cancelBase = context.WithCancel(context.Background())

		ds.httpServer = &http.Server{
			Addr:              fmt.Sprintf(":%d", ds.config.Port),
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       readTimeout,
			WriteTimeout:      0,
			IdleTimeout:       60 * time.Second,
			BaseContext:       func(net.Listener) context.Context { return ds.baseCtx },
		}

		listener, err := net.Listen("tcp", ds.httpServer.Addr)
		if err != nil {
			serverErr = err
			return
		}
		ds.isReady.Store(true)
		ds.logger.Info("listening", zap.String("addr", ds.httpServer.Addr))

		go func() {
			err := ds.httpServer.Serve(listener)
			ds.isReady.Store(false)
			if err != nil && err != http.ErrServerClosed {
				ds.logger.Error("http server error", zap.Error(err))
				ds.serveErr <- err
				return
			}
			ds.logger.Debug("http server stopped serving")
			close(ds.serveErr)
		}()
	})
	return serverErr
}

func (ds *DiffractLLMServer) ServeError() <-chan error { return ds.serveErr }

func (ds *DiffractLLMServer) Shutdown(ctx context.Context, streamGrace time.Duration) error {
	if ds.httpServer == nil {
		return nil
	}
	ds.isReady.Store(false)

	done := make(chan error, 1)
	go func() { done <- ds.httpServer.Shutdown(ctx) }()

	select {
	case err := <-done:
		return err
	case <-time.After(streamGrace):
		ds.logger.Warn("streams still open, cancelling", zap.Duration("after", streamGrace))
		ds.cancelBase()
		return <-done
	}
}
func (ds *DiffractLLMServer) Status() bool {
	return ds.isReady.Load()
}
