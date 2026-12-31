package services

import (
	"errors"
	"net/http"

	"github.com/safebucket/safebucket/internal/activity"
	"github.com/safebucket/safebucket/internal/cache"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	h "github.com/safebucket/safebucket/internal/helpers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/outbox"
	"github.com/safebucket/safebucket/internal/rbac"
	"github.com/safebucket/safebucket/internal/sql"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AdminUserService struct {
	DB    *gorm.DB
	Cache cache.ICache
}

func (s AdminUserService) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", handlers.GetListHandler(s.GetUserList))

	r.With(m.Validate[models.UserCreateBody]).Post("/", handlers.CreateHandler(s.CreateUser))

	r.Delete("/{id0}", handlers.DeleteHandler(s.DeleteUser))

	return r
}

func (s AdminUserService) CreateUser(
	logger *zap.Logger,
	_ models.UserClaims,
	_ uuid.UUIDs,
	body models.UserCreateBody,
) (models.User, error) {
	newUser := models.User{
		FirstName:    body.FirstName,
		LastName:     body.LastName,
		Email:        body.Email,
		ProviderType: models.LocalProviderType,
		ProviderKey:  string(models.LocalProviderType),
		Role:         models.RoleUser,
	}

	result := s.DB.Where("email = ?", newUser.Email).Find(&newUser)
	if result.RowsAffected == 0 {
		hash, err := h.CreateHash(body.Password)
		if err != nil {
			return models.User{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
		}
		newUser.HashedPassword = hash

		err = s.DB.Transaction(func(tx *gorm.DB) error {
			if createErr := sql.CreateUserWithInvites(logger, tx, &newUser); createErr != nil {
				return createErr
			}

			action := models.Activity{
				Message: activity.UserCreated,
				Object:  newUser.ToActivity(),
				Filter: activity.NewLogFilter(models.ActivityFields{
					Action:     rbac.ActionCreate.String(),
					ObjectType: rbac.ResourceUser.String(),
					UserID:     newUser.ID.String(),
				}),
			}

			return outbox.AddActivities(tx, action)
		})
		if err != nil {
			return models.User{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
		}

		return newUser, nil
	}
	return models.User{}, apierrors.New(http.StatusConflict, apierrors.CodeUserAlreadyExists)
}

func (s AdminUserService) GetUserList(logger *zap.Logger, _ models.UserClaims, _ uuid.UUIDs) []models.UserListItem {
	var users []models.User
	s.DB.Find(&users)

	enabled, err := sql.VerifiedMFAUserIDs(s.DB)
	if err != nil {
		logger.Error("Failed to fetch user MFA status", zap.Error(err))
	}

	result := make([]models.UserListItem, 0, len(users))
	for _, user := range users {
		result = append(result, models.UserListItem{
			ID:           user.ID,
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Email:        user.Email,
			ProviderType: user.ProviderType,
			ProviderKey:  user.ProviderKey,
			Role:         user.Role,
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
			MFAEnabled:   enabled[user.ID],
		})
	}
	return result
}

func (s AdminUserService) DeleteUser(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) error {
	userID := ids[0]

	if err := cache.RevokeAllSessions(s.Cache, userID.String()); err != nil {
		logger.Error("Failed to revoke user sessions", zap.Error(err))
	}

	var deletedUser models.User
	if err := s.DB.Where("id = ?", userID).First(&deletedUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
		}
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", userID).Delete(&models.User{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		result = tx.Where("user_id = ?", userID).Delete(&models.Membership{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user memberships",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		result = tx.Where("user_id = ?", userID).Delete(&models.TeamMember{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user team memberships",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		result = tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Challenge{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user challenges",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		result = tx.Unscoped().Where("user_id = ?", userID).Delete(&models.MFADevice{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user MFA devices",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		result = tx.Where("created_by = ?", userID.String()).Delete(&models.Invite{})
		if result.Error != nil {
			logger.Error(
				"Failed to delete user-created invites",
				zap.Error(result.Error),
				zap.String("user_id", userID.String()),
			)
			return result.Error
		}

		action := models.Activity{
			Message: activity.UserDeleted,
			Object:  deletedUser.ToActivity(),
			Filter: activity.NewLogFilter(models.ActivityFields{
				Action:     rbac.ActionDelete.String(),
				ObjectType: rbac.ResourceUser.String(),
				UserID:     user.UserID.String(),
			}),
		}
		if logErr := outbox.AddActivities(tx, action); logErr != nil {
			logger.Error("Failed to log user deletion activity", zap.Error(logErr))
			return logErr
		}

		return nil
	})

	if err != nil {
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}

	logger.Info(
		"User successfully deleted",
		zap.String("user_id", userID.String()),
		zap.String("email", user.Email),
	)
	return nil
}
