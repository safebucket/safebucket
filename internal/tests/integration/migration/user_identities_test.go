//go:build integration

package migration_test

import (
	"testing"
	"time"

	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/tests/integration/bootstrap"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const userIdentitiesVersion = 19

func insertLegacyUser(
	t *testing.T,
	db *gorm.DB,
	email string,
	provider models.ProviderType,
	key string,
	extra map[string]any,
) uuid.UUID {
	t.Helper()
	id := uuid.New()
	row := map[string]any{
		"id": id, "email": email, "role": models.RoleUser, "provider_type": provider, "provider_key": key,
		"created_at": time.Now(), "updated_at": time.Now(),
	}
	for column, value := range extra {
		row[column] = value
	}
	require.NoError(t, db.Table("users").Create(row).Error)
	return id
}

func TestUserIdentitiesMigration(t *testing.T) {
	for _, scenario := range bootstrap.ActiveScenarios() {
		t.Run(scenario, func(t *testing.T) {
			dialect := bootstrap.LoadScenario(t, scenario).Database.Type
			db := bootstrap.NewDBProvider(t, dialect).Connect(t)
			sqlDB, err := db.DB()
			require.NoError(t, err)
			require.NoError(t, bootstrap.MigrateUpTo(sqlDB, dialect, userIdentitiesVersion-1))

			local := insertLegacyUser(t, db, "alice@example.com", models.LocalProviderType, "local",
				map[string]any{"role": models.RoleAdmin, "hashed_password": "hash"})
			oidc := insertLegacyUser(t, db, "alice@example.com", models.OIDCProviderType, "sso", nil)
			ldap := insertLegacyUser(t, db, "bob@example.com", models.LDAPProviderType, "directory", nil)
			insertLegacyUser(t, db, "gone@example.com", models.OIDCProviderType, "sso",
				map[string]any{"deleted_at": time.Now()})

			require.NoError(t, bootstrap.MigrateUpTo(sqlDB, dialect, userIdentitiesVersion))

			var users []models.User
			require.NoError(t, db.Preload("Identities").Find(&users).Error)
			require.Len(t, users, 3, "accounts sharing an email are not merged")
			byID := map[uuid.UUID]models.User{}
			for _, user := range users {
				byID[user.ID] = user
			}

			assert.Empty(t, byID[local].Identities)
			assert.Equal(t, models.RoleAdmin, byID[local].Role)

			require.Len(t, byID[oidc].Identities, 1)
			assert.Equal(t, "sso", byID[oidc].Identities[0].ProviderKey)
			assert.Empty(t, byID[oidc].Identities[0].Subject)
			assert.Equal(t, models.RoleUser, byID[oidc].Role)

			require.Len(t, byID[ldap].Identities, 1)
			assert.Equal(t, "bob@example.com", byID[ldap].Identities[0].Subject)

			var identities int64
			require.NoError(t, db.Model(&models.UserIdentity{}).Count(&identities).Error)
			assert.Equal(t, int64(2), identities, "deleted users get no identity")

			require.NoError(t, bootstrap.MigrateDownTo(sqlDB, dialect, userIdentitiesVersion-1))
			keys := map[uuid.UUID]string{}
			for _, id := range []uuid.UUID{local, oidc, ldap} {
				var key string
				require.NoError(t, db.Table("users").Where("id = ?", id).Pluck("provider_key", &key).Error)
				keys[id] = key
			}
			assert.Equal(t, map[uuid.UUID]string{local: "local", oidc: "sso", ldap: "directory"}, keys)
		})
	}
}
