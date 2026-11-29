package catalog

import (
	"context"
	"net/http"
	"testing"

	"diffractllm/internal/worker"
)

// Test hooks for the external store tests in catalog_store_test.go. They compile only with tests.

func (c *ModelCatalog) LoadAllForTest() error                    { return c.loadAll() }
func (c *ModelCatalog) LoadModelsForTest() error                 { return c.loadModels() }
func (c *ModelCatalog) ModelsForTest() *ModelSnapshot            { return c.models.Load() }
func (c *ModelCatalog) BasePricingForTest() *BasePricingSnapshot { return c.basePricing.Load() }
func (c *ModelCatalog) CustomPricingForTest() *CustomPriceSnapshot {
	return c.customPricing.Load()
}

func (c *ModelCatalog) SyncCatalogForTest(ctx context.Context) (worker.Detail, error) {
	return c.syncCatalog(ctx)
}

func (c *ModelCatalog) TriggerForTest(job string) error { return c.workers.Trigger(job) }

// Shared with the internal tests.
const FeedOneChatForTest = feedOneChat

func ServeForTest(t *testing.T, body string) (*CatalogSource, *http.Client) { return serve(t, body) }
