package sql

import (
	"errors"
	"net/http"

	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/rbac"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func GetUserByID(db *gorm.DB, userID uuid.UUID) (models.User, error) {
	var user models.User

	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.User{}, apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
		}
		return models.User{}, err
	}

	return user, nil
}

func FindLocalUserByEmail(db *gorm.DB, email string) (models.User, bool, error) {
	var user models.User
	result := db.Preload("MFADevices", "is_verified = ?", true).
		Where("email = ? AND hashed_password IS NOT NULL", models.NormalizeEmail(email)).
		Find(&user)
	return user, result.RowsAffected > 0, result.Error
}

// ResolveIdentity returns the account linked to an external identity, creating it on first login.
func ResolveIdentity(
	logger *zap.Logger,
	db *gorm.DB,
	identity models.UserIdentity,
	user models.User,
) (models.User, error) {
	err := db.Transaction(func(tx *gorm.DB) error {
		existing, found, err := findIdentity(tx, identity, user.Email)
		if err != nil {
			return err
		}

		if found {
			if existing.Subject != identity.Subject {
				claim := models.UserIdentity{Issuer: identity.Issuer, Subject: identity.Subject}
				if err = tx.Model(&existing).Updates(claim).Error; err != nil {
					return err
				}
			}
			email := user.Email
			user = models.User{}
			if err = tx.Preload("MFADevices", "is_verified = ?", true).
				Where("id = ?", existing.UserID).First(&user).Error; err != nil {
				return err
			}
			return refreshEmail(logger, tx, &user, email)
		}

		taken, err := emailTaken(tx, user.Email)
		if err != nil {
			return err
		}
		if taken {
			return apierrors.New(http.StatusConflict, apierrors.CodeAccountExistsOtherProvider)
		}

		user.Role = models.RoleUser
		if err = CreateUserWithInvites(logger, tx, &user); err != nil {
			return err
		}
		identity.UserID = user.ID
		return tx.Create(&identity).Error
	})
	return user, err
}

func findIdentity(tx *gorm.DB, identity models.UserIdentity, email string) (models.UserIdentity, bool, error) {
	query := tx.Where("issuer = ? AND subject = ?", identity.Issuer, identity.Subject)
	if identity.ProviderType != models.OIDCProviderType {
		query = query.Where("provider_key = ?", identity.ProviderKey)
	}

	var existing models.UserIdentity
	result := query.Find(&existing)
	if result.Error != nil || result.RowsAffected > 0 {
		return existing, result.RowsAffected > 0, result.Error
	}

	// Accounts without a unique ID are matched by email until their next login.
	email = models.NormalizeEmail(email)
	result = tx.Where(`provider_key = ? AND (subject IS NULL OR (provider_type = ? AND subject = ?))
AND user_id IN (SELECT id FROM users WHERE email = ? AND deleted_at IS NULL)`,
		identity.ProviderKey, models.LDAPProviderType, email, email).
		Find(&existing)
	return existing, result.RowsAffected > 0, result.Error
}

func emailTaken(tx *gorm.DB, email string) (bool, error) {
	var count int64
	err := tx.Model(&models.User{}).Where("email = ?", models.NormalizeEmail(email)).Count(&count).Error
	return count > 0, err
}

func refreshEmail(logger *zap.Logger, tx *gorm.DB, user *models.User, email string) error {
	email = models.NormalizeEmail(email)
	if email == user.Email {
		return nil
	}

	taken, err := emailTaken(tx, email)
	if err != nil {
		return err
	}
	if taken {
		logger.Warn("Email changed at the provider but belongs to another account, keeping the previous one",
			zap.String("user_id", user.ID.String()))
		return nil
	}

	return tx.Model(user).Update("email", email).Error
}

func CreateUserWithInvites(
	logger *zap.Logger,
	db *gorm.DB,
	user *models.User,
) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			logger.Error("Error creating user", zap.Error(err))
			return err
		}

		var invites []models.Invite
		if err := tx.Preload("Bucket").
			Where("email = ?", models.NormalizeEmail(user.Email)).
			Find(&invites).
			Error; err != nil {
			logger.Error("Failed to fetch user invites", zap.Error(err))
			return err
		}

		for _, invite := range invites {
			if err := rbac.CreateMembership(tx, user.ID, invite.BucketID, invite.Group); err != nil {
				logger.Error("Failed to create membership from invite", zap.Error(err),
					zap.String("group", string(invite.Group)),
					zap.String("bucket_id", invite.BucketID.String()))
				return err
			}

			if err := tx.Delete(&invite).Error; err != nil {
				logger.Error("Failed to delete processed invite", zap.Error(err),
					zap.String("invite_id", invite.ID.String()))
				return err
			}
		}

		return nil
	})
}
