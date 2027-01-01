package catalog

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/logging"
	"diffractllm/internal/worker"
)

const JobCatalogSync = "catalog_sync"

type ModelSnapshot struct {
	entries    []ModelMetadata
	metadata   map[kinds.CatalogKey]*ModelMetadata
	byProvider map[kinds.Provider]map[string]struct{}
	syncedAt   time.Time
}

type BasePricingSnapshot struct {
	base     map[kinds.CatalogKey]*PricingVariant
	variants map[kinds.CatalogKey][]*PricingVariant
}

func newBasePricingSnapshot(rows []PricingVariant) *BasePricingSnapshot {
	snapshot := &BasePricingSnapshot{
		base:     make(map[kinds.CatalogKey]*PricingVariant, len(rows)),
		variants: make(map[kinds.CatalogKey][]*PricingVariant),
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

func (s *BasePricingSnapshot) find(key kinds.CatalogKey, selectorKey string) *PricingVariant {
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

type CustomPriceSnapshot map[kinds.CatalogKey]*CustomScopePricing

type ModelCatalog struct {
	models        atomic.Pointer[ModelSnapshot]
	basePricing   atomic.Pointer[BasePricingSnapshot]
	customPricing atomic.Pointer[CustomPriceSnapshot]

	store  Store
	logger *zap.Logger
	cfg    config.ModelCatalogConfig

	customMu sync.Mutex
	client   *http.Client

	settings   atomic.Pointer[Settings] // console-editable, see settings.go
	settingsMu sync.Mutex

	workers *worker.Group

	syncedDigest string // feed digest the store and snapshots hold; only the sync job touches it
}

func NewModelCatalog(store Store, cfg config.ModelCatalogConfig) *ModelCatalog {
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

	detail = worker.Detail{
		"models_fetched":   len(*models),
		"variants_fetched": len(*variants),
		"models_unknown":   src.TotalUnknown,
		"models_invalid":   src.TotalInvalid,
		"invalid_examples": src.InvalidExamples,
		"aliases_resolved": src.TotalAliases,
		"rows_folded":      src.TotalFolded,
		"limits_dropped":   src.DroppedLimits,
		"digest":           src.Digest,
		"unchanged":        src.Digest == c.syncedDigest,
	}
	// The same feed bytes as the last successful sync: the store and snapshots already hold them, so
	// skip rewriting all ~8,500 rows each interval. Custom prices reload on their own changes.
	if src.Digest == c.syncedDigest {
		return detail, nil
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

	// Set only after the write and the loads succeed, so a failed sync is retried in full.
	c.syncedDigest = src.Digest
	for _, w := range src.warnings {
		c.logger.Warn(w.message, zap.String("model", w.rawKey), zap.Error(w.reason))
	}
	c.logger.Info("catalog updated", zap.Int("models", len(*models)), zap.Int("stored", len(c.models.Load().entries)), zap.Int("prices", len(*variants)),
		zap.Int("unknown", src.TotalUnknown), zap.Int("invalid", src.TotalInvalid), zap.Strings("invalid_examples", src.InvalidExamples),
		zap.Int("aliases", src.TotalAliases), zap.Int("folded", src.TotalFolded), zap.Int("limits_dropped", src.DroppedLimits))
	return detail, nil
}

func (c *ModelCatalog) loadModels() error {
	models, err := c.store.ListModelMetadata()
	if err != nil {
		return fmt.Errorf("load model metadata: %w", err)
	}
	metadata := make(map[kinds.CatalogKey]*ModelMetadata, len(models))
	byProvider := make(map[kinds.Provider]map[string]struct{})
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
	variants, err := c.store.ListModelPricing()
	if err != nil {
		return fmt.Errorf("load base pricing: %w", err)
	}

	snapshot := newBasePricingSnapshot(variants)
	c.basePricing.Store(snapshot)
	return nil
}

func (c *ModelCatalog) loadCustomPricing() error {
	c.customMu.Lock()
	defer c.customMu.Unlock()

	custom, err := c.store.ListCustomPricing()
	if err != nil {
		return fmt.Errorf("load custom pricing: %w", err)
	}

	tempCustom := make(CustomPriceSnapshot, len(custom))
	for _, cp := range custom {
		ck := cp.CustomPricingKey()
		scoped, exists := tempCustom[ck]
		if !exists {
			scoped = &CustomScopePricing{
				Provider:   make(map[kinds.Provider]*CustomPricing),
				VirtualKey: make(map[string]*CustomPricing),
			}
			tempCustom[ck] = scoped
		}

		switch cp.ScopeType {
		case ScopeGlobal:
			scoped.Global = cp
		case ScopeProvider:
			if cp.ScopeProvider != nil {
				scoped.Provider[*cp.ScopeProvider] = cp
			}
		case ScopeVirtualKey:
			if cp.ScopeVirtualkeyID != nil {
				scoped.VirtualKey[*cp.ScopeVirtualkeyID] = cp
			}
		}
	}

	c.customPricing.Store(&tempCustom)
	return nil
}

func (c *ModelCatalog) Lookup(key kinds.CatalogKey) (*ModelMetadata, bool) {
	snap := c.models.Load()
	if snap == nil {
		return nil, false
	}
	md, ok := snap.metadata[key]
	return md, ok
}

// SupportsEndpoint reports whether the feed lets key's model serve endpoint, such as "/v1/responses". Only a row
// that lists supported_endpoints without it says no; a row with no list, or no row at all, says yes, as bifrost
// (ModelCaps.SupportsResponsesEndpoint). A Responses key falls back to the model's chat row, as prices do.
func (c *ModelCatalog) SupportsEndpoint(key kinds.CatalogKey, endpoint string) bool {
	md, ok := c.Lookup(key)
	if !ok && key.ModelType == kinds.ModelTypeResponses {
		key.ModelType = kinds.ModelTypeChat
		md, ok = c.Lookup(key)
	}
	if !ok || len(md.Details.SupportedEndpoints) == 0 {
		return true
	}
	for _, e := range md.Details.SupportedEndpoints {
		if strings.Contains(e, endpoint) {
			return true
		}
	}
	return false
}

func (c *ModelCatalog) Ready() bool {
	snap := c.models.Load()
	base := c.basePricing.Load()
	return snap != nil && len(snap.entries) > 0 && base != nil && base.Len() > 0
}
func (c *ModelCatalog) HasModel(provider kinds.Provider, modelName string) bool {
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

func (c *ModelCatalog) ModelsForProvider(provider kinds.Provider) []string {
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
// per-token price is the same on both APIs. A Responses-only model (o3-pro) has its own row. A decisions call
// falls back the same way, and is billed at the chat row's _decisions rates where the row has them (as Bifrost
// does: a model served natively on a decisions endpoint carries its decision rates on its chat row).
func (c *ModelCatalog) ResolvePrice(virtualKeyID string, key kinds.CatalogKey, selectorKey string) *Pricing {
	p := c.resolvePrice(virtualKeyID, key, selectorKey)
	if p != nil || (key.ModelType != kinds.ModelTypeResponses && key.ModelType != kinds.ModelTypeDecisions) {
		return p
	}
	decisions := key.ModelType == kinds.ModelTypeDecisions
	key.ModelType = kinds.ModelTypeChat
	p = c.resolvePrice(virtualKeyID, key, selectorKey)
	if p == nil || !decisions {
		return p
	}
	dp := p.decisionsRates()
	return &dp
}

// WithToolPricing adds the rates of the built-in tools in u that the model row does not have: code interpreter
// sessions from the provider's container row, image_generation tokens from the image model's row. It returns a
// copy; the catalog's rows do not change. A tool with no row costs 0, as in bifrost.
func (c *ModelCatalog) WithToolPricing(virtualKeyID string, provider kinds.Provider, pricing *Pricing, u *kinds.Usage) *Pricing {
	needSession := u.CodeSessions > 0 && pricing.CodeInterpreterCostPerSession == nil
	needImage := u.ImageGenTool != nil
	if !needSession && !needImage {
		return pricing
	}
	out := *pricing
	if needSession {
		if row := c.ResolvePrice(virtualKeyID, kinds.CatalogKey{Provider: provider, ModelName: "container", ModelType: kinds.ModelTypeChat}, EmptySelectorKey); row != nil {
			out.CodeInterpreterCostPerSession = row.CodeInterpreterCostPerSession
		}
	}
	if needImage {
		out.ImageGenTool = c.ResolvePrice(virtualKeyID, kinds.CatalogKey{Provider: provider, ModelName: u.ImageGenModel, ModelType: kinds.ModelTypeImageGeneration}, EmptySelectorKey)
	}
	return &out
}

func (c *ModelCatalog) resolvePrice(virtualKeyID string, key kinds.CatalogKey, selectorKey string) *Pricing {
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
		merged := MergePricing(bp.Pricing, vkPrice.Pricing)
		return &merged
	}
	if provPrice, found := scoped.Provider[key.Provider]; found {
		merged := MergePricing(bp.Pricing, provPrice.Pricing)
		return &merged
	}
	if scoped.Global != nil {
		merged := MergePricing(bp.Pricing, scoped.Global.Pricing)
		return &merged
	}
	return &bp.Pricing
}

func (c *ModelCatalog) Models(provider kinds.Provider) []ModelMetadata {
	snap := c.models.Load()
	if snap == nil {
		return nil
	}
	out := make([]ModelMetadata, 0, len(snap.entries))
	for i := range snap.entries {
		if provider == "" || snap.entries[i].Provider == provider {
			out = append(out, snap.entries[i])
		}
	}
	return out
}

func (c *ModelCatalog) ModelCount(provider kinds.Provider) int {
	snap := c.models.Load()
	if snap == nil {
		return 0
	}
	return len(snap.byProvider[provider])
}

func (c *ModelCatalog) BasePrice(key kinds.CatalogKey) *Pricing {
	snap := c.basePricing.Load()
	if snap == nil {
		return nil
	}
	variant := snap.find(key, EmptySelectorKey)
	if variant == nil {
		return nil
	}
	return &variant.Pricing
}
