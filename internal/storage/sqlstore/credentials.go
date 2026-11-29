package sqlstore

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
)

type StoreCredential struct {
	ID            string                      `gorm:"primaryKey;type:text" json:"id"`
	ProviderID    string                      `gorm:"not null;type:text;index" json:"provider_id"`
	Provider      StoreProvider               `gorm:"foreignKey:ProviderID;references:ID" json:"provider"`
	Name          string                      `gorm:"type:text" json:"name"`
	APIKey        *string                     `gorm:"type:text" json:"-"` // encrypted
	Enabled       bool                        `gorm:"not null;default:true" json:"enabled"`
	ExpiryAt      *time.Time                  `json:"expires_at,omitempty"`
	AllowedModels []string                    `gorm:"serializer:json;type:text" json:"allowed_models"`
	BlockedModels []string                    `gorm:"serializer:json;type:text" json:"blocked_models"`
	Endpoint      string                      `gorm:"type:text" json:"endpoint"`
	Aliases       map[string]credential.Alias `gorm:"serializer:json;type:text" json:"aliases"`

	AzureAuthMode     *string  `gorm:"type:text" json:"azure_auth_mode,omitempty"`
	AzureTenantID     *string  `gorm:"type:text" json:"azure_tenant_id,omitempty"`
	AzureClientID     *string  `gorm:"type:text" json:"azure_client_id,omitempty"`
	AzureClientSecret *string  `gorm:"type:text" json:"-"` // encrypted
	AzureScopes       []string `gorm:"serializer:json;type:text" json:"azure_scopes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (StoreCredential) TableName() string { return "credentials" }

func (s *StoreCredential) secrets() []**string {
	return []**string{
		&s.APIKey,
		&s.AzureClientSecret,
	}
}

func (s *StoreCredential) BeforeSave(tx *gorm.DB) error {
	encKey := tx.Statement.Context.Value(aesKeyPass{}).([]byte)
	for _, field := range s.secrets() {
		if *field == nil {
			continue
		}
		encrypted, err := encryptKey(*field, encKey)
		if err != nil {
			return fmt.Errorf("error while encrypting credential secret: %w", err)
		}
		*field = encrypted
	}
	return nil
}

func (s *StoreCredential) AfterFind(tx *gorm.DB) error {
	if mask, _ := tx.Statement.Context.Value(maskSecrets{}).(bool); mask {
		for _, field := range s.secrets() {
			if *field == nil {
				continue
			}
			masked := SecretMask
			*field = &masked
		}
		return nil
	}

	decKey := tx.Statement.Context.Value(aesKeyPass{}).([]byte)
	for _, field := range s.secrets() {
		if *field == nil {
			continue
		}
		decrypted, err := decryptKey(*field, decKey)
		if err != nil {
			return fmt.Errorf("error while decrypting credential secret: %w", err)
		}
		*field = decrypted
	}
	return nil
}

func (s *StoreCredential) ToCore() *credential.Credential {
	cred := &credential.Credential{
		ID:            s.ID,
		Provider:      kinds.Provider(s.Provider.Name),
		Name:          s.Name,
		APIKey:        deref(s.APIKey),
		Enabled:       s.Enabled,
		ExpiryAt:      s.ExpiryAt,
		AllowedModels: s.AllowedModels,
		BlockedModels: s.BlockedModels,
		Endpoint:      s.Endpoint,
		Aliases:       s.Aliases,
	}
	if cred.Provider == kinds.ProviderAzure && s.AzureAuthMode != nil {
		cred.Settings.Azure = &credential.AzureSettings{
			AuthMode:     credential.AzureAuthMode(deref(s.AzureAuthMode)),
			TenantID:     deref(s.AzureTenantID),
			ClientID:     deref(s.AzureClientID),
			ClientSecret: deref(s.AzureClientSecret),
			Scopes:       s.AzureScopes,
		}
	}
	return cred
}

func newStoreCredential(cred *credential.Credential, providerID string, now time.Time) StoreCredential {
	row := StoreCredential{
		ID:            uuid.Must(uuid.NewV7()).String(),
		ProviderID:    providerID,
		Name:          cred.Name,
		APIKey:        optKey(cred.APIKey),
		Enabled:       cred.Enabled,
		ExpiryAt:      cred.ExpiryAt,
		AllowedModels: cred.AllowedModels,
		BlockedModels: cred.BlockedModels,
		Endpoint:      cred.Endpoint,
		Aliases:       cred.Aliases,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	applyAzureSettings(&row, cred)
	return row
}

func applyAzureSettings(row *StoreCredential, cred *credential.Credential) {
	azure := cred.Settings.Azure
	if azure == nil {
		return
	}
	row.AzureAuthMode = optKey(string(azure.AuthMode))
	row.AzureTenantID = optKey(azure.TenantID)
	row.AzureClientID = optKey(azure.ClientID)
	row.AzureClientSecret = optKey(azure.ClientSecret)
	row.AzureScopes = azure.Scopes
}

func (s *Store) CreateCredential(cred *credential.Credential) (*StoreCredential, error) {
	if err := cred.Validate(); err != nil {
		return nil, fmt.Errorf("invalid credential: %w", err)
	}

	var payload StoreCredential
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		provider, err := s.resolveProvider(tx, cred.Provider)
		if err != nil {
			return err
		}
		payload = newStoreCredential(cred, provider.ID, time.Now())
		return tx.Create(&payload).Error
	})
	if err != nil {
		return nil, fmt.Errorf("create credential for %q: %w", cred.Provider, err)
	}
	return s.GetCredential(payload.ID)
}

func (s *Store) GetCredential(id string) (*StoreCredential, error) {
	var row StoreCredential
	if err := s.DB.Preload("Provider").Where("id = ?", id).First(&row).Error; err != nil {
		return nil, fmt.Errorf("credential %q not found: %w", id, err)
	}
	return &row, nil
}

func (s *Store) ListCredentialsByProviderRedacted(provider kinds.Provider) ([]StoreCredential, error) {
	var rows []StoreCredential
	if err := s.redacted().Preload("Provider").
		Joins("JOIN providers ON providers.id = credentials.provider_id").
		Where("providers.name = ?", string(provider)).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list credentials for %q: %w", provider, err)
	}
	return rows, nil
}

func (s *Store) ListCredentialsRedacted() ([]StoreCredential, error) {
	var rows []StoreCredential
	if err := s.redacted().Preload("Provider").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list credentials: %w", err)
	}
	return rows, nil
}

func (s *Store) GetCredentialRedacted(id string) (*StoreCredential, error) {
	var row StoreCredential
	if err := s.redacted().Preload("Provider").Where("id = ?", id).First(&row).Error; err != nil {
		return nil, fmt.Errorf("credential %q not found: %w", id, err)
	}
	return &row, nil
}

func (s *Store) ListCredentials() ([]StoreCredential, error) {
	var rows []StoreCredential
	if err := s.DB.Preload("Provider").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list credentials: %w", err)
	}
	return rows, nil
}

func (s *Store) ListCredentialsByProvider(provider kinds.Provider) ([]StoreCredential, error) {
	var rows []StoreCredential
	if err := s.DB.Preload("Provider").
		Joins("JOIN providers ON providers.id = credentials.provider_id").
		Where("providers.name = ?", string(provider)).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list credentials for %q: %w", provider, err)
	}
	return rows, nil
}

type UpdateCredentialRequest struct {
	Name          *string                        `json:"name,omitempty"`
	APIKey        *string                        `json:"api_key,omitempty"`
	Enabled       *bool                          `json:"enabled,omitempty"`
	ExpiryAt      *time.Time                     `json:"expires_at,omitempty"`
	ClearExpiry   bool                           `json:"clear_expiry,omitempty"` // a nil expires_at means "unchanged"
	AllowedModels *[]string                      `json:"allowed_models,omitempty"`
	BlockedModels *[]string                      `json:"blocked_models,omitempty"`
	Endpoint      *string                        `json:"endpoint,omitempty"`
	Aliases       *map[string]credential.Alias   `json:"aliases,omitempty"`
	Settings      *credential.CredentialSettings `json:"settings,omitempty"`
}

func (r UpdateCredentialRequest) applyTo(cred *credential.Credential) {
	if r.Name != nil {
		cred.Name = *r.Name
	}
	if r.Enabled != nil {
		cred.Enabled = *r.Enabled
	}
	if r.ExpiryAt != nil {
		cred.ExpiryAt = r.ExpiryAt
	}
	if r.ClearExpiry {
		cred.ExpiryAt = nil
	}
	if r.AllowedModels != nil {
		cred.AllowedModels = *r.AllowedModels
	}
	if r.BlockedModels != nil {
		cred.BlockedModels = *r.BlockedModels
	}
	if r.Endpoint != nil {
		cred.Endpoint = *r.Endpoint
	}
	if r.Aliases != nil {
		cred.Aliases = *r.Aliases
	}

	if r.APIKey != nil && *r.APIKey != "" && *r.APIKey != SecretMask {
		cred.APIKey = *r.APIKey
	}

	if r.Settings != nil && r.Settings.Azure != nil {
		azure := *r.Settings.Azure
		if azure.ClientSecret == SecretMask {
			azure.ClientSecret = ""
		}
		if azure.ClientSecret == "" && azure.AuthMode == credential.AzureAuthServicePrincipal {
			if cred.Settings.Azure != nil {
				azure.ClientSecret = cred.Settings.Azure.ClientSecret
			}
		}
		cred.Settings.Azure = &azure
	}
}

func (s *Store) UpdateCredential(id string, req UpdateCredentialRequest) (*StoreCredential, error) {
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var existing StoreCredential
		if err := tx.Preload("Provider").Where("id = ?", id).First(&existing).Error; err != nil {
			return fmt.Errorf("credential %q not found: %w", id, err)
		}

		candidate := *existing.ToCore()
		req.applyTo(&candidate)

		if err := candidate.Validate(); err != nil {
			return fmt.Errorf("invalid credential: %w", err)
		}

		next := newStoreCredential(&candidate, existing.ProviderID, time.Now())
		next.ID = existing.ID
		next.CreatedAt = existing.CreatedAt

		if err := tx.Model(&next).Select(
			"name", "api_key", "enabled", "expiry_at",
			"allowed_models", "blocked_models", "endpoint", "aliases",
			"azure_api_version", "azure_auth_mode", "azure_tenant_id",
			"azure_client_id", "azure_client_secret", "azure_scopes",
			"updated_at",
		).Updates(&next).Error; err != nil {
			return fmt.Errorf("update credential %q: %w", id, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetCredential(id)
}

func (s *Store) DeleteCredential(id string) error {
	res := s.DB.Where("id = ?", id).Delete(&StoreCredential{})
	if res.Error != nil {
		return fmt.Errorf("delete credential %q: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("credential %q not found", id)
	}
	return nil
}
