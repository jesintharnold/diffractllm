package modelcatalog

import (
	"context"
	config "diffractllm/configs"
	"diffractllm/internal/core"
	"diffractllm/internal/dbstore"
	"diffractllm/internal/observability/logging"
	"diffractllm/internal/worker"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

const JobCatalogSync = "catalog_sync"

type ModelSnapshot struct {
	entries    []core.ModelMetadata
	metadata   map[core.CatalogKey]*core.ModelMetadata
	byProvider map[core.Provider]map[string]struct{}
	syncedAt   time.Time
}

type BasePricingSnapshot struct {
	base     map[core.CatalogKey]*core.PricingVariant
	variants map[core.CatalogKey][]*core.PricingVariant
}

func newBasePricingSnapshot(rows []core.PricingVariant) *BasePricingSnapshot {
	snapshot := &BasePricingSnapshot{
		base:     make(map[core.CatalogKey]*core.PricingVariant, len(rows)),
		variants: make(map[core.CatalogKey][]*core.PricingVariant),
	}

	for i := range rows {
		variant := &rows[i]
		key := variant.CatalogKey()
		existing, seen := snapshot.base[key]
		if !seen || (variant.Selectors.IsEmpty() && !existing.Selectors.IsEmpty()) {
			snapshot.base[key] = variant
		}
		snapshot.variants[key] = append(snapshot.variants[key], variant)
	}

	for key, bucket := range snapshot.variants {
		if len(bucket) < 2 {
			delete(snapshot.variants, key)
		}
	}
	return snapshot
}

func (s *BasePricingSnapshot) find(key core.CatalogKey, selectorKey string) *core.PricingVariant {
	if bucket, ok := s.variants[key]; ok {
		for _, variant := range bucket {
			if variant.Selectors.CanonicalKey() == selectorKey {
				return variant
			}
		}
	}
	return s.base[key]
}

func (s *BasePricingSnapshot) Len() int { return len(s.base) }

type CustomPriceSnapshot map[core.CatalogKey]*core.CustomScopePricing

type ModelCatalog struct {
	models        atomic.Pointer[ModelSnapshot]
	basePricing   atomic.Pointer[BasePricingSnapshot]
	customPricing atomic.Pointer[CustomPriceSnapshot]

	store  *dbstore.Store
	logger *zap.Logger
	cfg    config.ModelCatalogConfig

	customMu sync.Mutex
	client   *http.Client

	settings   atomic.Pointer[Settings] // console-editable, see settings.go
	settingsMu sync.Mutex

	workers *worker.Group

	logLastDigest string // feed digest of the last sync; only the sync job touches it
}

func NewModelCatalog(store *dbstore.Store, cfg config.ModelCatalogConfig) *ModelCatalog {
	return &ModelCatalog{
		store:  store,
		cfg:    cfg,
		logger: logging.For("catalog"),
		client: &http.Client{Timeout: maxFetchTimeout}, // each sync narrows it to the setting
	}
}

func (c *ModelCatalog) Start(ctx context.Context) error {
	if err := c.loadAll(); err != nil {
		return fmt.Errorf("catalog load: %w", err)
	}
	if snap := c.models.Load(); snap != nil && len(snap.entries) > 0 {
		c.logger.Info("catalog loaded", zap.Int("models", len(snap.entries)), zap.Int("priced_models", c.basePricing.Load().Len()))
	}
	if err := c.loadSettings(); err != nil {
		return fmt.Errorf("catalog settings: %w", err)
	}
	settings := c.Settings()
	firstBoot := !c.Ready()

	c.workers = worker.NewGroup("catalog")
	err := c.workers.Add(
		&worker.Job{
			Name:       JobCatalogSync,
			Interval:   settings.Interval(),
			RunAtStart: firstBoot, // an empty catalog syncs once even with auto sync off
			Run:        c.syncCatalog,
		},
	)
	if err != nil {
		return err
	}
	if err := c.workers.SetPaused(JobCatalogSync, !settings.AutoSync); err != nil {
		return err
	}
	return c.workers.Start(ctx)
}

func (c *ModelCatalog) loadAll() error {
	if err := c.loadModels(); err != nil {
		return err
	}
	if err := c.loadBasePricing(); err != nil {
		return err
	}
	return c.loadCustomPricing()
}

func (c *ModelCatalog) Shutdown(ctx context.Context) error { return c.workers.Shutdown(ctx) }

func (c *ModelCatalog) Stats() []worker.JobStats {
	return c.workers.Stats()
}

func (c *ModelCatalog) SyncNow() error {
	return c.workers.Trigger(JobCatalogSync)
}

func (c *ModelCatalog) ReloadCustomPricing() error {
	return c.loadCustomPricing()
}

func (c *ModelCatalog) syncCatalog(ctx context.Context) (detail worker.Detail, err error) {
	ctx, cancel := context.WithTimeout(ctx, c.Settings().Timeout())
	defer cancel()

	src := &CatalogSource{URL: c.cfg.SourceURL}
	models, variants, err := src.Fetch(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("fetch catalog feed: %w", err)
	}

	if err := c.store.BulkSyncModelMetadata(*models); err != nil {
		return nil, fmt.Errorf("write model metadata: %w", err)
	}
	if err := c.store.BulkSyncModelPricing(*variants); err != nil {
		return nil, fmt.Errorf("write model pricing: %w", err)
	}

	if err := c.loadModels(); err != nil {
		return nil, err
	}
	if err := c.loadBasePricing(); err != nil {
		return nil, err
	}
	if err := c.loadCustomPricing(); err != nil {
		return nil, err
	}

	// Runs every sync; Info only when the feed changed, failures are logged by the worker.
	if src.Digest != c.logLastDigest {
		c.logLastDigest = src.Digest
		c.logger.Info("catalog updated", zap.Int("models", len(*models)), zap.Int("prices", len(*variants)),
			zap.Int("unknown_provider", src.TotalUnknown))
	}

	return worker.Detail{
		"models_fetched":   len(*models),
		"variants_fetched": len(*variants),
		"models_unknown":   src.TotalUnknown,
		"digest":           src.Digest,
	}, nil
}

func (c *ModelCatalog) loadModels() error {
	rows, err := c.store.ListModelMetadata()
	if err != nil {
		return fmt.Errorf("load model metadata: %w", err)
	}

	models := make([]core.ModelMetadata, 0, len(rows))
	for i := range rows {
		models = append(models, rows[i].ToCore())
	}
	metadata := make(map[core.CatalogKey]*core.ModelMetadata, len(models))
	byProvider := make(map[core.Provider]map[string]struct{})
	for i := range models {
		md := &models[i]
		metadata[md.CatalogKey()] = md

		names, ok := byProvider[md.Provider]
		if !ok {
			names = make(map[string]struct{})
			byProvider[md.Provider] = names
		}
		names[md.ModelName] = struct{}{}
	}

	syncedAt, err := c.store.LatestModelSync()
	if err != nil {
		return fmt.Errorf("load model sync time: %w", err)
	}
	c.models.Store(&ModelSnapshot{entries: models, metadata: metadata, byProvider: byProvider, syncedAt: syncedAt})
	return nil
}

func (c *ModelCatalog) LastSyncAt() time.Time {
	if snap := c.models.Load(); snap != nil {
		return snap.syncedAt
	}
	return time.Time{}
}

func (c *ModelCatalog) loadBasePricing() error {
	rows, err := c.store.ListModelPricing()
	if err != nil {
		return fmt.Errorf("load base pricing: %w", err)
	}

	variants := make([]core.PricingVariant, 0, len(rows))
	for i := range rows {
		variants = append(variants, rows[i].ToCore())
	}

	snapshot := newBasePricingSnapshot(variants)
	c.basePricing.Store(snapshot)
	return nil
}

func (c *ModelCatalog) loadCustomPricing() error {
	c.customMu.Lock()
	defer c.customMu.Unlock()

	rows, err := c.store.ListCustomPricing()
	if err != nil {
		return fmt.Errorf("load custom pricing: %w", err)
	}

	tempCustom := make(CustomPriceSnapshot, len(rows))
	for i := range rows {
		cp := rows[i].ToCore()
		ck := cp.CustomPricingKey()
		scoped, exists := tempCustom[ck]
		if !exists {
			scoped = &core.CustomScopePricing{
				Provider:   make(map[core.Provider]*core.CustomPricing),
				VirtualKey: make(map[string]*core.CustomPricing),
			}
			tempCustom[ck] = scoped
		}

		switch cp.ScopeType {
		case core.ScopeGlobal:
			scoped.Global = cp
		case core.ScopeProvider:
			if cp.ScopeProvider != nil {
				scoped.Provider[*cp.ScopeProvider] = cp
			}
		case core.ScopeVirtualKey:
			if cp.ScopeVirtualkeyID != nil {
				scoped.VirtualKey[*cp.ScopeVirtualkeyID] = cp
			}
		}
	}

	c.customPricing.Store(&tempCustom)
	return nil
}

func (c *ModelCatalog) Lookup(key core.CatalogKey) (*core.ModelMetadata, bool) {
	snap := c.models.Load()
	if snap == nil {
		return nil, false
	}
	md, ok := snap.metadata[key]
	return md, ok
}

func (c *ModelCatalog) Ready() bool {
	snap := c.models.Load()
	base := c.basePricing.Load()
	return snap != nil && len(snap.entries) > 0 && base != nil && base.Len() > 0
}
func (c *ModelCatalog) HasModel(provider core.Provider, modelName string) bool {
	snap := c.models.Load()
	if snap == nil {
		return false
	}
	names, ok := snap.byProvider[provider]
	if !ok {
		return false
	}
	_, ok = names[modelName]
	return ok
}

func (c *ModelCatalog) ModelsForProvider(provider core.Provider) []string {
	snap := c.models.Load()
	if snap == nil {
		return nil
	}
	out := make([]string, 0, 16)
	for i := range snap.entries {
		if snap.entries[i].Provider == provider {
			out = append(out, snap.entries[i].ModelName)
		}
	}
	return out
}

// ResolvePrice falls back to the chat price for a Responses call: most models have only a chat row, and the
// per-token price is the same on both APIs. A Responses-only model (o3-pro) has its own row.
func (c *ModelCatalog) ResolvePrice(virtualKeyID string, key core.CatalogKey, selectorKey string) *core.Pricing {
	if p := c.resolvePrice(virtualKeyID, key, selectorKey); p != nil || key.ModelType != core.ModelTypeResponses {
		return p
	}
	key.ModelType = core.ModelTypeChat
	return c.resolvePrice(virtualKeyID, key, selectorKey)
}

// WithToolPricing adds the rates of the built-in tools in u that the model row does not have: code interpreter
// sessions from the provider's container row, image_generation tokens from the image model's row. It returns a
// copy; the catalog's rows do not change. A tool with no row costs 0, as in bifrost.
func (c *ModelCatalog) WithToolPricing(virtualKeyID string, provider core.Provider, pricing *core.Pricing, u *core.Usage) *core.Pricing {
	needSession := u.CodeSessions > 0 && pricing.CodeInterpreterCostPerSession == nil
	needImage := u.ImageGenTool != nil
	if !needSession && !needImage {
		return pricing
	}
	out := *pricing
	if needSession {
		if row := c.ResolvePrice(virtualKeyID, core.CatalogKey{Provider: provider, ModelName: "container", ModelType: core.ModelTypeChat}, core.EmptySelectorKey); row != nil {
			out.CodeInterpreterCostPerSession = row.CodeInterpreterCostPerSession
		}
	}
	if needImage {
		out.ImageGenTool = c.ResolvePrice(virtualKeyID, core.CatalogKey{Provider: provider, ModelName: u.ImageGenModel, ModelType: core.ModelTypeImageGeneration}, core.EmptySelectorKey)
	}
	return &out
}

func (c *ModelCatalog) resolvePrice(virtualKeyID string, key core.CatalogKey, selectorKey string) *core.Pricing {
	basePtr := c.basePricing.Load()
	if basePtr == nil {
		return nil
	}
	bp := basePtr.find(key, selectorKey)
	if bp == nil {
		return nil
	}

	customPtr := c.customPricing.Load()
	if customPtr == nil {
		return &bp.Pricing
	}
	scoped, ok := (*customPtr)[key.CustomPricingKey()]
	if !ok {
		return &bp.Pricing
	}

	if vkPrice, found := scoped.VirtualKey[virtualKeyID]; found {
		merged := core.MergePricing(bp.Pricing, vkPrice.Pricing)
		return &merged
	}
	if provPrice, found := scoped.Provider[key.Provider]; found {
		merged := core.MergePricing(bp.Pricing, provPrice.Pricing)
		return &merged
	}
	if scoped.Global != nil {
		merged := core.MergePricing(bp.Pricing, scoped.Global.Pricing)
		return &merged
	}
	return &bp.Pricing
}

func (c *ModelCatalog) Models(provider core.Provider) []core.ModelMetadata {
	snap := c.models.Load()
	if snap == nil {
		return nil
	}
	out := make([]core.ModelMetadata, 0, len(snap.entries))
	for i := range snap.entries {
		if provider == "" || snap.entries[i].Provider == provider {
			out = append(out, snap.entries[i])
		}
	}
	return out
}

func (c *ModelCatalog) ModelCount(provider core.Provider) int {
	snap := c.models.Load()
	if snap == nil {
		return 0
	}
	return len(snap.byProvider[provider])
}

func (c *ModelCatalog) BasePrice(key core.CatalogKey) *core.Pricing {
	snap := c.basePricing.Load()
	if snap == nil {
		return nil
	}
	variant := snap.find(key, core.EmptySelectorKey)
	if variant == nil {
		return nil
	}
	return &variant.Pricing
}
