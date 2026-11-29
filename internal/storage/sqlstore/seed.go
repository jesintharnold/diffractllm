package sqlstore

import (
	"fmt"

	"diffractllm/internal/core/kinds"
)

func (s *Store) seedProviders() error {
	if err := s.UpsertProviders(s.DB, kinds.SupportedProviders()); err != nil {
		return fmt.Errorf("seed providers: %w", err)
	}
	return nil
}
