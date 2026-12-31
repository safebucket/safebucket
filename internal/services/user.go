package services

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/cache"
	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	h "github.com/safebucket/safebucket/internal/helpers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/notifier"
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
	Providers          configuration.Providers
	AllowUserSearch    bool
}

func (s UserService) Routes() chi.Router {
	r := chi.NewRouter()

	r.With(m.AuthorizeRole(models.RoleUser)).
		With(m.ValidateQuery[models.UserSearchQueryParams]).
		Get("/search", handlers.GetOneWithQueryHandler(s.SearchUsers))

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

func (s UserService) SearchUsers(
	logger *zap.Logger,
	user models.UserClaims,
	_ uuid.UUIDs,
	query models.UserSearchQueryParams,
) (models.Page[models.UserSearchResult], error) {
	page := models.Page[models.UserSearchResult]{Data: []models.UserSearchResult{}}

	if !s.AllowUserSearch {
		return page, apierrors.New(http.StatusForbidden, apierrors.CodeForbidden)
	}

	sharing := s.Providers[user.Provider].SharingOptions
	if !sharing.Allowed {
		return page, nil
	}

	users, err := sql.SearchUsers(s.DB, user.Email, sharing.Domains, query.Search)
	if err != nil {
		logger.Error("Failed to search users", zap.Error(err))
		return page, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}

	page.Data = users
	return page, nil
}

func (s UserService) GetUser(
	_ *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) (models.User, error) {
	var user models.User
	result := s.DB.Preload("Identities").Where("id = ?", ids[0]).First(&user)
	if result.RowsAffected == 0 {
		return user, apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
	}
	user.ProviderType = user.Provider()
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
		if loaded.HashedPassword == "" {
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
	_ *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) (models.UserStatsResponse, error) {
	userID := ids[0]

	var user models.User
	result := s.DB.Where("id = ?", userID).First(&user)
	if result.RowsAffected == 0 {
		return models.UserStatsResponse{}, apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
	}

	var totalBuckets int64
	s.DB.Model(&models.Membership{}).
		Joins("INNER JOIN buckets ON memberships.bucket_id = buckets.id").
		Where("memberships.user_id = ? AND memberships.deleted_at IS NULL AND buckets.deleted_at IS NULL", userID).
		Count(&totalBuckets)

	var totalFiles int64
	s.DB.Model(&models.File{}).
		Joins("INNER JOIN memberships ON files.bucket_id = memberships.bucket_id").
		Joins("INNER JOIN buckets ON files.bucket_id = buckets.id").
		Where("memberships.user_id = ? AND memberships.deleted_at IS NULL AND buckets.deleted_at IS NULL", userID).
		Count(&totalFiles)

	return models.UserStatsResponse{
		TotalFiles:   int(totalFiles),
		TotalBuckets: int(totalBuckets),
	}, nil
}
