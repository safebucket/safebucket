package services

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/activity"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/outbox"
	"github.com/safebucket/safebucket/internal/rbac"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TeamService struct {
	DB *gorm.DB
}

func (s TeamService) Routes() chi.Router {
	r := chi.NewRouter()

	r.With(m.AuthorizeRole(models.RoleGuest)).
		Get("/", handlers.GetListHandler(s.GetTeamList))

	r.With(m.AuthorizeRole(models.RoleAdmin)).
		With(m.Validate[models.TeamBody]).
		Post("/", handlers.CreateHandler(s.CreateTeam))

	r.Route("/{id0}", func(r chi.Router) {
		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleMember, 0)).
			Get("/", handlers.GetOneHandler(s.GetTeam))

		r.With(m.AuthorizeRole(models.RoleAdmin)).
			With(m.Validate[models.TeamBody]).
			Patch("/", handlers.BodyHandler(s.UpdateTeam))
	})

	return r
}

func (s TeamService) GetTeamList(logger *zap.Logger, user models.UserClaims, _ uuid.UUIDs) []models.TeamResponse {
	query := s.DB.Model(&models.Team{})
	if user.Role != models.RoleAdmin {
		query = query.Where("id IN (SELECT team_id FROM team_members WHERE user_id = ?)", user.UserID)
	}

	teams := []models.TeamResponse{}
	err := query.Select(`teams.*,
(SELECT MAX(role) FROM team_members WHERE team_id = teams.id AND user_id = ?) AS current_user_role,
(SELECT COUNT(DISTINCT user_id) FROM team_members WHERE team_id = teams.id) AS member_count,
(SELECT COUNT(*) FROM team_buckets tb JOIN buckets b ON b.id = tb.bucket_id
	WHERE tb.team_id = teams.id AND b.deleted_at IS NULL) AS bucket_count`, user.UserID).
		Order("name").
		Scan(&teams).Error
	if err != nil {
		logger.Error("Failed to list teams", zap.Error(err))
		return []models.TeamResponse{}
	}
	return teams
}

func (s TeamService) CreateTeam(
	logger *zap.Logger,
	user models.UserClaims,
	_ uuid.UUIDs,
	body models.TeamBody,
) (models.TeamResponse, error) {
	team := models.Team{Name: body.Name}
	if body.Description != nil {
		team.Description = *body.Description
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&team)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return apierrors.New(http.StatusConflict, apierrors.CodeTeamNameConflict)
		}
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamCreated, user.UserID, team, nil))
	})
	if err != nil {
		logger.Error("Failed to create team", zap.Error(err))
		return models.TeamResponse{}, apierrors.OrNew(err, http.StatusInternalServerError, apierrors.CodeCreateFailed)
	}

	return models.TeamResponse{
		ID:          team.ID,
		Name:        team.Name,
		Description: team.Description,
		CreatedAt:   team.CreatedAt,
		UpdatedAt:   team.UpdatedAt,
	}, nil
}

func (s TeamService) GetTeam(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) (models.TeamResponse, error) {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return models.TeamResponse{}, err
	}

	role, err := rbac.GetTeamRole(s.DB, user.UserID, team.ID)
	if err != nil {
		logger.Error("Failed to get the user's team role", zap.Error(err))
		return models.TeamResponse{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}

	return models.TeamResponse{
		ID:              team.ID,
		Name:            team.Name,
		Description:     team.Description,
		CurrentUserRole: role,
		CreatedAt:       team.CreatedAt,
		UpdatedAt:       team.UpdatedAt,
	}, nil
}

func (s TeamService) UpdateTeam(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.TeamBody,
) error {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}

	var taken int64
	if err = s.DB.Model(&models.Team{}).
		Where("name = ? AND id <> ?", body.Name, team.ID).
		Count(&taken).
		Error; err != nil {
		logger.Error("Failed to check the team name", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeUpdateFailed)
	}
	if taken > 0 {
		return apierrors.New(http.StatusConflict, apierrors.CodeTeamNameConflict)
	}

	changes := map[string]models.ActivityChange{}
	if body.Name != team.Name {
		changes["name"] = models.ActivityChange{From: team.Name, To: body.Name}
		team.Name = body.Name
	}
	if body.Description != nil && *body.Description != team.Description {
		changes["description"] = models.ActivityChange{From: team.Description, To: *body.Description}
		team.Description = *body.Description
	}
	if len(changes) == 0 {
		return nil
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		update := map[string]any{"name": team.Name, "description": team.Description}
		if updateErr := tx.Model(&team).Updates(update).Error; updateErr != nil {
			return updateErr
		}
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamUpdated, user.UserID, team, changes))
	})
	if err != nil {
		logger.Error("Failed to update team", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeUpdateFailed)
	}
	return nil
}

func (s TeamService) findTeam(teamID uuid.UUID) (models.Team, error) {
	var team models.Team
	result := s.DB.Where("id = ?", teamID).Find(&team)
	if result.Error != nil {
		return team, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	if result.RowsAffected == 0 {
		return team, apierrors.New(http.StatusNotFound, apierrors.CodeTeamNotFound)
	}
	return team, nil
}
