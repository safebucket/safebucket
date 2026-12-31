package services

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

func TestGetUserList(t *testing.T) {
	t.Run("reports verified MFA without changing existing user fields", func(t *testing.T) {
		db := setupUserServiceTestDB(t)
		service := AdminUserService{DB: db}
		users := []models.User{
			{
				FirstName: "Verified", LastName: "Admin", Email: "verified@example.com",
				Role: models.RoleAdmin, HashedPassword: "password-hash",
			},
			{FirstName: "Pending", LastName: "User", Email: "pending@example.com", Role: models.RoleUser},
			{Email: "no-devices@example.com", Role: models.RoleGuest},
			{Email: "deleted@example.com", Role: models.RoleUser, HashedPassword: "password-hash"},
		}
		for i := range users {
			require.NoError(t, db.Create(&users[i]).Error)
		}
		identities := []models.UserIdentity{
			{UserID: users[1].ID, ProviderKey: "company-sso", ProviderType: models.OIDCProviderType, Subject: "sub-1"},
			{UserID: users[2].ID, ProviderKey: "directory", ProviderType: models.LDAPProviderType, Subject: "uid=2"},
		}
		for i := range identities {
			require.NoError(t, db.Create(&identities[i]).Error)
		}
		for i, verifiedStates := range [][]bool{{true, true, false}, {false}, {}, {true}} {
			for j, verified := range verifiedStates {
				device := models.MFADevice{
					UserID: users[i].ID, Name: fmt.Sprintf("device-%d", j),
					Type: models.MFADeviceTypeTOTP, EncryptedSecret: "encrypted-secret", IsVerified: verified,
				}
				require.NoError(t, db.Create(&device).Error)
			}
		}
		require.NoError(t, db.Delete(&users[3]).Error)

		queries := 0
		require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:count_queries", func(_ *gorm.DB) {
			queries++
		}))

		result := service.GetUserList(zap.NewNop(), models.UserClaims{}, nil)
		require.Len(t, result, 3)
		require.Equal(t, 3, queries)

		byID := make(map[uuid.UUID]models.UserListItem, len(result))
		for _, item := range result {
			byID[item.ID] = item
		}
		require.NotContains(t, byID, users[3].ID)

		expectedProviders := []models.ProviderType{
			models.LocalProviderType, models.OIDCProviderType, models.LDAPProviderType,
		}
		for i, user := range users[:3] {
			item, ok := byID[user.ID]
			require.True(t, ok)
			require.Equal(t, i == 0, item.MFAEnabled)
			require.Equal(t, expectedProviders[i], item.ProviderType)
			require.Equal(t, user.Email, item.Email)
			require.Equal(t, user.FirstName, item.FirstName)
			require.Equal(t, user.LastName, item.LastName)
			require.Equal(t, user.Role, item.Role)
		}
	})

	t.Run("returns an empty array when there are no users", func(t *testing.T) {
		service := AdminUserService{DB: setupUserServiceTestDB(t)}
		result := service.GetUserList(zap.NewNop(), models.UserClaims{}, nil)
		payload, err := json.Marshal(result)
		require.NoError(t, err)
		require.JSONEq(t, "[]", string(payload))
	})

	t.Run("logs MFA lookup failures and keeps the user list available", func(t *testing.T) {
		db := setupUserServiceTestDB(t)
		service := AdminUserService{DB: db}
		user := models.User{Email: "lookup-failure@example.com", Role: models.RoleUser}
		require.NoError(t, db.Create(&user).Error)
		require.NoError(t, db.Migrator().DropTable(&models.MFADevice{}))
		core, logs := observer.New(zap.ErrorLevel)

		result := service.GetUserList(zap.New(core), models.UserClaims{}, nil)
		require.Len(t, result, 1)
		require.Equal(t, user.ID, result[0].ID)
		require.False(t, result[0].MFAEnabled)
		require.Equal(t, 1, logs.Len())
		require.Contains(t, logs.All()[0].ContextMap(), "error")
	})
}
