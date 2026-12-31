package services

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/cache"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	h "github.com/safebucket/safebucket/internal/helpers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/notifier"
	"github.com/safebucket/safebucket/internal/rbac"
	"github.com/safebucket/safebucket/internal/sql"

	"github.com/alexedwards/argon2id"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserService struct {
	DB                 *gorm.DB
	Cache              cache.ICache
	AuthConfig         models.AuthConfig
	Notifier           notifier.INotifier
	RefreshTokenExpiry int
}

func (s UserService) Routes() chi.Router {
	r := chi.NewRouter()

	r.Route("/{id0}", func(r chi.Router) {
		r.With(m.AuthorizeSelfOrAdmin(0)).
			Get("/", handlers.GetOneHandler(s.GetUser))

		r.With(m.AuthorizeSelfOrAdmin(0)).
			With(m.Validate[models.UserUpdateBody]).Patch("/", handlers.BodyHandler(s.UpdateUser))

		r.With(m.AuthorizeSelfOrAdmin(0)).
			Get("/stats", handlers.GetOneHandler(s.GetUserStats))

		r.Mount("/sessions", SessionService{
			DB:                 s.DB,
			Cache:              s.Cache,
			RefreshTokenExpiry: s.RefreshTokenExpiry,
		}.Routes())
	})
	return r
}

func (s UserService) GetUser(
	_ *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) (models.User, error) {
	var user models.User
	result := s.DB.Where("id = ?", ids[0]).First(&user)
	if result.RowsAffected == 0 {
		return user, apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
	}
	return user, nil
}

func (s UserService) UpdateUser(
	_ *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
	body models.UserUpdateBody,
) error {
	user := models.User{ID: ids[0]}

	updatedUser := models.User{
		FirstName: body.FirstName,
		LastName:  body.LastName,
	}

	if body.OldPassword != "" && body.NewPassword != "" {
		loaded, err := sql.GetUserByID(s.DB, ids[0])
		if err != nil {
			return err
		}
		if loaded.ProviderType != models.LocalProviderType {
			return apierrors.New(http.StatusForbidden, apierrors.CodePasswordChangeNotAllowed)
		}
		user = loaded

		match, err := argon2id.ComparePasswordAndHash(body.OldPassword, user.HashedPassword)
		if err != nil {
			return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
		}
		if !match {
			return apierrors.New(http.StatusUnauthorized, apierrors.CodeIncorrectPassword)
		}

		hash, err := h.CreateHash(body.NewPassword)
		if err != nil {
			return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
		}

		updatedUser.HashedPassword = hash
	} else {
		result := s.DB.Where(user, "id").Find(&user)
		if result.RowsAffected == 0 {
			return apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
		}
	}

	result := s.DB.Model(&user).Updates(updatedUser)
	if result.RowsAffected == 0 {
		return apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
	}
	return nil
}

func (s UserService) GetUserStats(
	logger *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) (models.UserStatsResponse, error) {
	userID := ids[0]

	var user models.User
	result := s.DB.Where("id = ?", userID).First(&user)
	if result.RowsAffected == 0 {
		return models.UserStatsResponse{}, apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
	}

	accessible, err := rbac.GetAccessibleBucketIDs(s.DB, userID)
	if err != nil {
		logger.Error("Failed to get accessible buckets", zap.Error(err))
		return models.UserStatsResponse{}, apierrors.New(
			http.StatusInternalServerError,
			apierrors.CodeInternalServerError,
		)
	}

	var bucketIDs []uuid.UUID
	if len(accessible) > 0 {
		s.DB.Model(&models.Bucket{}).Where("id IN ?", accessible).Pluck("id", &bucketIDs)
	}

	var totalFiles int64
	if len(bucketIDs) > 0 {
		s.DB.Model(&models.File{}).Where("bucket_id IN ?", bucketIDs).Count(&totalFiles)
	}

	return models.UserStatsResponse{
		TotalFiles:   int(totalFiles),
		TotalBuckets: len(bucketIDs),
	}, nil
}
