package sql

import (
	"net/http"
	"testing"

	"github.com/safebucket/safebucket/internal/database"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupIdentityTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:?_fk=on"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	database.RunMigrations(sqlDB, database.DialectSQLite)
	database.RegisterCallbacks(db)
	return db
}

func TestResolveIdentity(t *testing.T) {
	logger := zap.NewNop()
	identity := models.UserIdentity{
		ProviderKey:  "sso",
		ProviderType: models.OIDCProviderType,
		Issuer:       "https://idp.example.com",
		Subject:      "sub-1",
	}

	requireEmailTaken := func(t *testing.T, err error) {
		t.Helper()
		var apiErr *apierrors.APIError
		require.ErrorAs(t, err, &apiErr)
		assert.Equal(t, http.StatusConflict, apiErr.Status)
		assert.Equal(t, apierrors.CodeAccountExistsOtherProvider, apiErr.Code)
	}

	t.Run("keeps the same account when the email changes at the provider", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		first, err := ResolveIdentity(logger, db, identity, models.User{Email: "alice@example.com"})
		require.NoError(t, err)

		second, err := ResolveIdentity(logger, db, identity, models.User{Email: "Alice.New@example.com"})
		require.NoError(t, err)
		assert.Equal(t, first.ID, second.ID)

		stored, err := GetUserByID(db, first.ID)
		require.NoError(t, err)
		assert.Equal(t, "alice.new@example.com", second.Email)
		assert.Equal(t, "alice.new@example.com", stored.Email)
	})

	t.Run("keeps the previous email when the new one belongs to another account", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		first, err := ResolveIdentity(logger, db, identity, models.User{Email: "alice@example.com"})
		require.NoError(t, err)
		require.NoError(t, db.Create(&models.User{Email: "bob@example.com", Role: models.RoleUser}).Error)

		second, err := ResolveIdentity(logger, db, identity, models.User{Email: "bob@example.com"})
		require.NoError(t, err)
		assert.Equal(t, first.ID, second.ID)
		assert.Equal(t, "alice@example.com", second.Email)
	})

	t.Run("moves an LDAP account from its email to the directory's unique ID", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		byEmail := models.UserIdentity{
			ProviderKey:  "directory",
			ProviderType: models.LDAPProviderType,
			Subject:      "alice@example.com",
		}
		first, err := ResolveIdentity(logger, db, byEmail, models.User{Email: "alice@example.com"})
		require.NoError(t, err)

		byID := byEmail
		byID.Subject = "uuid-1"
		for _, email := range []string{"alice@example.com", "alice.new@example.com"} {
			resolved, resolveErr := ResolveIdentity(logger, db, byID, models.User{Email: email})
			require.NoError(t, resolveErr)
			assert.Equal(t, first.ID, resolved.ID)
			assert.Equal(t, email, resolved.Email)
		}

		newcomer := byEmail
		newcomer.Subject = "uuid-2"
		_, err = ResolveIdentity(logger, db, newcomer, models.User{Email: "alice.new@example.com"})
		requireEmailTaken(t, err)
	})

	t.Run("gives a reassigned email no access to the previous owner's account", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		_, err := ResolveIdentity(logger, db, identity, models.User{Email: "alice@example.com"})
		require.NoError(t, err)

		newcomer := identity
		newcomer.Subject = "sub-2"
		_, err = ResolveIdentity(logger, db, newcomer, models.User{Email: "alice@example.com"})
		requireEmailTaken(t, err)
	})

	t.Run("does not trust a known subject coming from another issuer", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		_, err := ResolveIdentity(logger, db, identity, models.User{Email: "alice@example.com"})
		require.NoError(t, err)

		other := identity
		other.Issuer = "https://other-idp.example.com"
		_, err = ResolveIdentity(logger, db, other, models.User{Email: "alice@example.com"})
		requireEmailTaken(t, err)
	})

	t.Run("claims a migrated identity once and keeps duplicate accounts apart", func(t *testing.T) {
		db := setupIdentityTestDB(t)
		local := models.User{Email: "bob@example.com", Role: models.RoleAdmin, HashedPassword: "hash"}
		require.NoError(t, db.Create(&local).Error)
		sso := models.User{Email: "bob@example.com", Role: models.RoleUser}
		require.NoError(t, db.Create(&sso).Error)
		require.NoError(t, db.Create(&models.UserIdentity{
			UserID: sso.ID, ProviderKey: "sso", ProviderType: models.OIDCProviderType,
		}).Error)

		resolved, err := ResolveIdentity(logger, db, identity, models.User{Email: "BOB@example.com"})
		require.NoError(t, err)
		assert.Equal(t, sso.ID, resolved.ID)

		other := identity
		other.Subject = "sub-2"
		_, err = ResolveIdentity(logger, db, other, models.User{Email: "bob@example.com"})
		requireEmailTaken(t, err)
	})
}
