package server

import (
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
)

func (ds *DiffractLLMServer) handleModelCatalog(c *gin.Context) {
	if err := ds.ModelCatalog.SyncNow(); err != nil {
		adminErr(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "catalog sync triggered"})
}

// ---------- models ----------

type modelOption struct {
	ID        string `json:"id"`
	ModelName string `json:"model_name"`
	ModelType string `json:"model_type"`
}

type catalogEntry struct {
	catalog.ModelMetadata
	Pricing *catalog.Pricing `json:"pricing,omitempty"`
}

type catalogPage struct {
	Models []catalogEntry `json:"models"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

func (ds *DiffractLLMServer) listModels(c *gin.Context) {
	entries := ds.ModelCatalog.Models(kinds.Provider(c.Query("provider")))
	runnable := ds.runnableProviders()

	out := make([]modelOption, 0, len(entries))
	for i := range entries {
		if _, ok := runnable[entries[i].Provider]; !ok {
			continue
		}
		out = append(out, modelOption{
			ID:        entries[i].ID,
			ModelName: entries[i].ModelName,
			ModelType: entries[i].ModelType.String(),
		})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ModelName < out[j].ModelName })
	c.JSON(http.StatusOK, out)
}

func (ds *DiffractLLMServer) listModelCatalog(c *gin.Context) {
	var providers []kinds.Provider
	if provider := kinds.Provider(c.Query("provider")); provider != "" {
		if !ds.ProviderRegistry.Has(provider) {
			adminErr(c, http.StatusBadRequest, "provider has no registered adapter in this build")
			return
		}
		providers = []kinds.Provider{provider}
	} else {
		configured, err := ds.configuredProviders()
		if err != nil {
			adminErr(c, http.StatusInternalServerError, "listing providers")
			return
		}
		providers = configured
	}

	pricing := c.Query("pricing")
	if pricing != "" && pricing != "priced" && pricing != "unpriced" {
		adminErr(c, http.StatusBadRequest, "pricing must be priced or unpriced")
		return
	}
	query := strings.ToLower(strings.TrimSpace(c.Query("q")))
	modelType := c.Query("type")

	limit, offset := pageParams(c, 100, 500)

	var entries []catalog.ModelMetadata
	for _, provider := range providers {
		for _, m := range ds.ModelCatalog.Models(provider) {
			if query != "" && !strings.Contains(strings.ToLower(m.ModelName), query) &&
				!strings.Contains(string(m.Provider), query) {
				continue
			}
			if modelType != "" && m.ModelType.String() != modelType {
				continue
			}
			if pricing != "" && (ds.ModelCatalog.BasePrice(m.CatalogKey()) != nil) != (pricing == "priced") {
				continue
			}
			entries = append(entries, m)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Provider != entries[j].Provider {
			return entries[i].Provider < entries[j].Provider
		}
		return entries[i].ModelName < entries[j].ModelName
	})

	total := len(entries)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	window := entries[offset:end]

	models := make([]catalogEntry, 0, len(window))
	for i := range window {
		models = append(models, catalogEntry{
			ModelMetadata: window[i],
			Pricing:       ds.ModelCatalog.BasePrice(window[i].CatalogKey()),
		})
	}

	c.JSON(http.StatusOK, catalogPage{Models: models, Total: total, Limit: limit, Offset: offset})
}

func (ds *DiffractLLMServer) configuredProviders() ([]kinds.Provider, error) {
	rows, err := ds.dbStore.ListProvidersRedacted()
	if err != nil {
		return nil, err
	}
	out := make([]kinds.Provider, 0, len(rows))
	for i := range rows {
		provider := kinds.Provider(rows[i].Name)
		if ds.ProviderRegistry.Has(provider) && len(ds.CredentialPlane.Credentials(provider)) > 0 {
			out = append(out, provider)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

type catalogSummary struct {
	Providers    []kinds.Provider       `json:"providers"`
	PerProvider  map[kinds.Provider]int `json:"provider_models"` // same counting as Models
	Models       int                    `json:"models"`
	Priced       int                    `json:"priced"`
	Unpriced     int                    `json:"unpriced"`
	Syncing      bool                   `json:"syncing"`
	LastRunAt    time.Time              `json:"last_run_at,omitzero"` // start of the latest run, ok or not
	LastSyncAt   time.Time              `json:"last_sync_at,omitzero"`
	LastError    string                 `json:"last_error,omitempty"`
	SyncInterval float64                `json:"sync_interval_seconds"`
}

func (ds *DiffractLLMServer) getCatalogSummary(c *gin.Context) {
	providers, err := ds.configuredProviders()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing providers")
		return
	}
	s := catalogSummary{Providers: providers, PerProvider: make(map[kinds.Provider]int, len(providers))}
	for _, provider := range providers {
		for _, m := range ds.ModelCatalog.Models(provider) {
			s.Models++
			s.PerProvider[provider]++
			if ds.ModelCatalog.BasePrice(m.CatalogKey()) != nil {
				s.Priced++
			}
		}
	}
	s.Unpriced = s.Models - s.Priced
	for _, job := range ds.ModelCatalog.Stats() {
		if job.Name == catalog.JobCatalogSync {
			s.Syncing = job.Running
			s.LastRunAt = job.LastRunAt
			s.LastSyncAt = job.LastSuccessAt
			s.LastError = job.LastError
			s.SyncInterval = job.Interval.Seconds()
		}
	}
	if s.LastSyncAt.IsZero() { // no sync since this process started
		if at, err := ds.dbStore.LatestModelSync(); err == nil {
			s.LastSyncAt = at.UTC()
		}
	}
	c.JSON(http.StatusOK, s)
}

func (ds *DiffractLLMServer) getCatalogSettings(c *gin.Context) {
	c.JSON(http.StatusOK, ds.ModelCatalog.Settings())
}

func (ds *DiffractLLMServer) putCatalogSettings(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var next catalog.Settings
	if err := c.ShouldBindJSON(&next); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := ds.ModelCatalog.UpdateSettings(next)
	if errors.Is(err, catalog.ErrInvalidSettings) {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		adminErr(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, saved)
}
