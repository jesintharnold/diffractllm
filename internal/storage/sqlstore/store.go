package sqlstore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"diffractllm/internal/logging"
)

type Store struct {
	DB     *gorm.DB
	logger *zap.Logger
}

var (
	globalStore *Store
	globalErr   error
	storeOnce   sync.Once
)

type aesKeyPass struct{}
type maskSecrets struct{}

const SecretMask = "*********"

func (s *Store) redacted() *gorm.DB {
	return s.DB.WithContext(context.WithValue(s.DB.Statement.Context, maskSecrets{}, true))
}

func NewStore(dbPath string, aespasskey string) (*Store, error) {
	storeOnce.Do(func() {
		globalStore, globalErr = openStore(dbPath, aespasskey)
	})
	return globalStore, globalErr
}

func openStore(dbPath string, aespasskey string) (*Store, error) {
	logger := logging.For("dbstore")
	// A fresh install has no data folder yet; create it as the DuckDB store does.
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("failed to create the sqlite db directory for %q: %w", dbPath, err)
	}
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		file, err := os.Create(dbPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create sqlite db file at %q: %w", dbPath, err)
		}
		file.Close()
	}

	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{Logger: gormLogger{log: logger, slow: logSlowQuery}})
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite db at %q: %w", dbPath, err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA cache_size = -64000",
		"PRAGMA temp_store = MEMORY",
	}
	for _, p := range pragmas {
		if _, err := sqlDB.Exec(p); err != nil {
			return nil, fmt.Errorf("failed to set pragma %q: %w", p, err)
		}
	}

	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	logger.Info("sqlite ready", zap.String("path", dbPath))

	ctx := context.WithValue(context.Background(), aesKeyPass{}, []byte(aespasskey))
	return &Store{
		DB:     gormDB.WithContext(ctx),
		logger: logger,
	}, nil
}

func (s *Store) Migrate() error {

	tables := []any{
		&StoreBudget{},
		&StoreProvider{},
		&StoreCredential{},
		&StoreModelMetadata{},
		&StoreModelPricing{},
		&StoreCustomModelPricing{},
		&StoreUsageRecord{},
		&StoreVirtualKey{},
		&StoreCatalogSettings{},
		&StoreSettingOverrides{},
	}
	return s.DB.AutoMigrate(tables...)
}

func (s *Store) Seed(mockEnabled bool) error {
	if err := s.seedProviders(); err != nil {
		return err
	}
	// if mockEnabled {
	// 	if err := s.seedMockData(); err != nil {
	// 		return err
	// 	}
	// }
	return nil
}

func (s *Store) Close() error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	return sqlDB.Close()
}
