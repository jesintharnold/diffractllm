package catalog

import "time"

// Store is what the catalog needs from the database. storage/sqlstore implements it; the catalog
// never imports the storage package, so sqlstore can use the catalog types without a cycle.
type Store interface {
	ListModelMetadata() ([]ModelMetadata, error)
	ListModelPricing() ([]PricingVariant, error)
	ListCustomPricing() ([]*CustomPricing, error)
	GetCatalogSettings() (*Settings, error)
	SaveCatalogSettings(Settings) error
	BulkSyncModelMetadata([]ModelMetadata) error
	BulkSyncModelPricing([]PricingVariant) error
	LatestModelSync() (time.Time, error)
}
