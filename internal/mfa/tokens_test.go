package mfa

import (
	"testing"

	"github.com/google/uuid"
	"github.com/safebucket/safebucket/internal/configuration"
	"github.com/safebucket/safebucket/internal/helpers"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const mfaTestJWTSecret = "mfa-test-secret-key-32-bytes-xxx"

func newMFATestUser() *models.User {
	return &models.User{
		ID:    uuid.New(),
		Email: "mfatest@example.com",
		Role:  models.RoleUser,
	}
}

func newMFATestConfig() models.AuthConfig {
	return models.AuthConfig{
		TokenSecret: mfaTestJWTSecret,
	}
}

func TestHandleMFARequired(t *testing.T) {
	logger := zap.NewNop()

	t.Run("returns a non-empty restricted access token", func(t *testing.T) {
		user := newMFATestUser()
		cfg := newMFATestConfig()

		token, err := HandleMFARequired(logger, cfg, user, string(models.LocalProviderType))

		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("token has MFA login audience", func(t *testing.T) {
		user := newMFATestUser()
		cfg := newMFATestConfig()

		token, err := HandleMFARequired(logger, cfg, user, string(models.LocalProviderType))
		require.NoError(t, err)

		claims, parseErr := helpers.ParseToken(cfg.TokenSecret, "Bearer "+token, true)
		require.NoError(t, parseErr)
		assert.Equal(t, configuration.AudienceMFALogin, claims.AudienceString())
	})

	t.Run("token embeds correct user identity", func(t *testing.T) {
		user := newMFATestUser()
		cfg := newMFATestConfig()

		token, err := HandleMFARequired(logger, cfg, user, string(models.LocalProviderType))
		require.NoError(t, err)

		claims, parseErr := helpers.ParseToken(cfg.TokenSecret, "Bearer "+token, true)
		require.NoError(t, parseErr)
		assert.Equal(t, user.ID, claims.UserID)
		assert.Equal(t, user.Email, claims.Email)
	})

	t.Run("token MFA flag is false before verification", func(t *testing.T) {
		user := newMFATestUser()
		cfg := newMFATestConfig()

		token, err := HandleMFARequired(logger, cfg, user, string(models.LocalProviderType))
		require.NoError(t, err)

		claims, parseErr := helpers.ParseToken(cfg.TokenSecret, "Bearer "+token, true)
		require.NoError(t, parseErr)
		assert.False(t, claims.MFA)
	})

	t.Run("token is parseable by the configured secret", func(t *testing.T) {
		user := newMFATestUser()
		cfg := newMFATestConfig()

		token, err := HandleMFARequired(logger, cfg, user, string(models.LocalProviderType))
		require.NoError(t, err)

		_, parseErr := helpers.ParseToken(cfg.TokenSecret, "Bearer "+token, true)
		require.NoError(t, parseErr)
	})
}
