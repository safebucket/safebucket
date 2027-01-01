package services

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/safebucket/safebucket/internal/activity"
	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	"github.com/safebucket/safebucket/internal/helpers"
	m "github.com/safebucket/safebucket/internal/middlewares"
	"github.com/safebucket/safebucket/internal/models"
	"github.com/safebucket/safebucket/internal/outbox"
	"github.com/safebucket/safebucket/internal/rbac"
	"github.com/safebucket/safebucket/internal/sql"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TeamService struct {
	DB        *gorm.DB
	Providers configuration.Providers
}

type teamMemberRow struct {
	UserID      uuid.UUID
	Source      models.TeamSource
	Role        models.TeamRole
	FirstName   string
	LastName    string
	Email       string
	ProviderKey string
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

		r.With(m.AuthorizeRole(models.RoleAdmin)).
			Delete("/", handlers.DeleteHandler(s.DeleteTeam))

		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleMember, 0)).
			Get("/members", handlers.GetListHandler(s.GetTeamMembers))

		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleOwner, 0)).
			With(m.Validate[models.TeamMemberBody]).
			Post("/members", handlers.BodyHandler(s.AddTeamMember))

		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleOwner, 0)).
			With(m.Validate[models.TeamMemberUpdateBody]).
			Patch("/members/{id1}", handlers.BodyHandler(s.UpdateTeamMember))

		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleOwner, 0)).
			Delete("/members/{id1}", handlers.DeleteHandler(s.DeleteTeamMember))

		r.With(m.AuthorizeTeam(s.DB, models.TeamRoleMember, 0)).
			Get("/buckets", handlers.GetListHandler(s.GetTeamBuckets))

		r.With(m.AuthorizeRole(models.RoleAdmin)).
			Get("/mappings", handlers.GetListHandler(s.GetTeamMappings))

		r.With(m.AuthorizeRole(models.RoleAdmin)).
			With(m.Validate[models.TeamMappingBody]).
			Post("/mappings", handlers.CreateHandler(s.CreateTeamMapping))

		r.With(m.AuthorizeRole(models.RoleAdmin)).
			Delete("/mappings/{id1}", handlers.DeleteHandler(s.DeleteTeamMapping))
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
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamCreated, user.UserID, team, "", nil))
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
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamUpdated, user.UserID, team, "", changes))
	})
	if err != nil {
		logger.Error("Failed to update team", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeUpdateFailed)
	}
	return nil
}

func (s TeamService) DeleteTeam(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) error {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if deleteErr := sql.DeleteTeam(tx, team.ID); deleteErr != nil {
			return deleteErr
		}
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamDeleted, user.UserID, team, "", nil))
	})
	if err != nil {
		logger.Error("Failed to delete team", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeDeleteFailed)
	}
	return nil
}

func (s TeamService) GetTeamMembers(
	logger *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) []models.TeamMemberResponse {
	var rows []teamMemberRow
	err := s.DB.Raw(`SELECT tm.user_id, tm.source, tm.role, u.first_name, u.last_name, u.email, u.provider_key
FROM team_members tm
JOIN users u ON u.id = tm.user_id
WHERE tm.team_id = ? AND u.deleted_at IS NULL
ORDER BY u.email, u.provider_key`, ids[0]).Scan(&rows).Error
	if err != nil {
		logger.Error("Failed to list team members", zap.Error(err))
		return []models.TeamMemberResponse{}
	}

	result := make([]models.TeamMemberResponse, 0, len(rows))
	index := map[uuid.UUID]int{}
	for _, row := range rows {
		i, seen := index[row.UserID]
		if !seen {
			index[row.UserID] = len(result)
			result = append(result, models.TeamMemberResponse{
				ID:          row.UserID,
				FirstName:   row.FirstName,
				LastName:    row.LastName,
				Email:       row.Email,
				ProviderKey: row.ProviderKey,
				TeamRole:    models.TeamRoleMember,
				Sources:     []models.TeamSource{},
			})
			i = len(result) - 1
		}
		result[i].Sources = append(result[i].Sources, row.Source)
		if row.Role == models.TeamRoleOwner {
			result[i].TeamRole = models.TeamRoleOwner
		}
	}
	for i := range result {
		slices.Sort(result[i].Sources)
	}
	return result
}

func (s TeamService) AddTeamMember(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.TeamMemberBody,
) error {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}

	sharing, err := s.callerSharing(user)
	if err != nil {
		return err
	}
	if err = helpers.CheckSharing(sharing, body.Email); err != nil {
		return err
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		var member models.User
		result := tx.Clauses(clause.Locking{Strength: "SHARE"}).
			Where("email = ? AND provider_key = ?", body.Email, body.ProviderKey).
			Find(&member)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return apierrors.New(http.StatusNotFound, apierrors.CodeUserNotFound)
		}
		if member.Role == models.RoleGuest {
			return apierrors.New(http.StatusConflict, apierrors.CodeTeamGuestNotAllowed)
		}

		row := models.TeamMember{
			UserID: member.ID,
			TeamID: team.ID,
			Source: models.TeamSourceManual,
			Role:   models.TeamRoleMember,
		}
		result = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		changes := map[string]models.ActivityChange{"source": {To: string(models.TeamSourceManual)}}
		return outbox.AddActivities(tx,
			activity.NewTeamActivity(activity.TeamMemberCreated, user.UserID, team, member.Email, changes))
	})
	if err != nil {
		logger.Error("Failed to add team member", zap.Error(err))
		return apierrors.OrNew(err, http.StatusInternalServerError, apierrors.CodeCreateFailed)
	}
	return nil
}

func (s TeamService) UpdateTeamMember(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.TeamMemberUpdateBody,
) error {
	if user.Role != models.RoleAdmin && ids[1] == user.UserID && body.TeamRole != models.TeamRoleOwner {
		return apierrors.New(http.StatusForbidden, apierrors.CodeForbidden)
	}

	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}
	member, rows, err := s.findMember(s.DB, team.ID, ids[1])
	if err != nil {
		return err
	}

	var manual *models.TeamMember
	for i := range rows {
		if rows[i].Source == models.TeamSourceManual {
			manual = &rows[i]
		}
	}
	current := models.TeamRoleMember
	if manual != nil {
		current = manual.Role
	}
	if current == body.TeamRole {
		return nil
	}

	changes := map[string]models.ActivityChange{"team_role": {From: string(current), To: string(body.TeamRole)}}
	if manual == nil {
		sharing, sharingErr := s.callerSharing(user)
		if sharingErr != nil {
			return sharingErr
		}
		if sharingErr = helpers.CheckSharing(sharing, member.Email); sharingErr != nil {
			return sharingErr
		}
		changes["source"] = models.ActivityChange{
			From: string(models.TeamSourceIDP),
			To:   string(models.TeamSourceIDP) + "," + string(models.TeamSourceManual),
		}
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if manual != nil {
			if updateErr := tx.Model(&models.TeamMember{}).
				Where("team_id = ? AND user_id = ? AND source = ?", team.ID, member.ID, models.TeamSourceManual).
				Update("role", body.TeamRole).Error; updateErr != nil {
				return updateErr
			}
		} else {
			var locked models.User
			result := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", member.ID).Find(&locked)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return apierrors.New(http.StatusNotFound, apierrors.CodeTeamMemberNotFound)
			}
			if locked.Role == models.RoleGuest {
				return apierrors.New(http.StatusConflict, apierrors.CodeTeamGuestNotAllowed)
			}
			row := models.TeamMember{
				UserID: member.ID,
				TeamID: team.ID,
				Source: models.TeamSourceManual,
				Role:   body.TeamRole,
			}
			if createErr := tx.Create(&row).Error; createErr != nil {
				return createErr
			}
		}
		return outbox.AddActivities(tx,
			activity.NewTeamActivity(activity.TeamMemberUpdated, user.UserID, team, member.Email, changes))
	})
	if err != nil {
		logger.Error("Failed to update team member", zap.Error(err))
		return apierrors.OrNew(err, http.StatusInternalServerError, apierrors.CodeUpdateFailed)
	}
	return nil
}

func (s TeamService) DeleteTeamMember(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) error {
	if user.Role != models.RoleAdmin && ids[1] == user.UserID {
		return apierrors.New(http.StatusForbidden, apierrors.CodeForbidden)
	}

	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}
	member, rows, err := s.findMember(s.DB, team.ID, ids[1])
	if err != nil {
		return err
	}

	sources := make([]string, 0, len(rows))
	for _, row := range rows {
		sources = append(sources, string(row.Source))
	}
	slices.Sort(sources)
	changes := map[string]models.ActivityChange{"source": {From: strings.Join(sources, ",")}}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if deleteErr := tx.Where("team_id = ? AND user_id = ?", team.ID, member.ID).
			Delete(&models.TeamMember{}).Error; deleteErr != nil {
			return deleteErr
		}
		return outbox.AddActivities(tx,
			activity.NewTeamActivity(activity.TeamMemberDeleted, user.UserID, team, member.Email, changes))
	})
	if err != nil {
		logger.Error("Failed to remove team member", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeDeleteFailed)
	}
	return nil
}

func (s TeamService) GetTeamBuckets(
	logger *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) []models.TeamBucketResponse {
	buckets := []models.TeamBucketResponse{}
	err := s.DB.Raw(`SELECT b.id, b.name, tb."group" FROM team_buckets tb
JOIN buckets b ON b.id = tb.bucket_id
WHERE tb.team_id = ? AND b.deleted_at IS NULL
ORDER BY b.name`, ids[0]).Scan(&buckets).Error
	if err != nil {
		logger.Error("Failed to list team buckets", zap.Error(err))
		return []models.TeamBucketResponse{}
	}
	return buckets
}

func (s TeamService) GetTeamMappings(
	logger *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) []models.TeamMappingResponse {
	mappings := []models.TeamMappingResponse{}
	err := s.DB.Model(&models.TeamMapping{}).
		Where("team_id = ?", ids[0]).
		Order("provider_key, external_group").
		Scan(&mappings).Error
	if err != nil {
		logger.Error("Failed to list team mappings", zap.Error(err))
		return []models.TeamMappingResponse{}
	}
	for i := range mappings {
		mappings[i].ProviderConfigured = s.Providers[mappings[i].ProviderKey].Type == models.OIDCProviderType
	}
	return mappings
}

func (s TeamService) CreateTeamMapping(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.TeamMappingBody,
) (models.TeamMappingResponse, error) {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return models.TeamMappingResponse{}, err
	}
	if s.Providers[body.ProviderKey].Type != models.OIDCProviderType {
		return models.TeamMappingResponse{}, apierrors.New(http.StatusBadRequest, apierrors.CodeInvalidProviderName)
	}

	sharing, err := s.callerSharing(user)
	if err != nil {
		return models.TeamMappingResponse{}, err
	}
	if err = helpers.CheckSharing(sharing); err != nil {
		return models.TeamMappingResponse{}, err
	}

	mapping := models.TeamMapping{TeamID: team.ID, ProviderKey: body.ProviderKey, ExternalGroup: body.ExternalGroup}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if createErr := tx.Create(&mapping).Error; createErr != nil {
			return createErr
		}
		changes := map[string]models.ActivityChange{
			"mapping": {To: mapping.ProviderKey + ": " + mapping.ExternalGroup},
		}
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamUpdated, user.UserID, team, "", changes))
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return models.TeamMappingResponse{}, apierrors.New(http.StatusConflict, apierrors.CodeTeamMappingExists)
	}
	if err != nil {
		logger.Error("Failed to create team mapping", zap.Error(err))
		return models.TeamMappingResponse{}, apierrors.New(http.StatusInternalServerError, apierrors.CodeCreateFailed)
	}

	return models.TeamMappingResponse{
		ID:                 mapping.ID,
		ProviderKey:        mapping.ProviderKey,
		ExternalGroup:      mapping.ExternalGroup,
		ProviderConfigured: true,
		CreatedAt:          mapping.CreatedAt,
	}, nil
}

func (s TeamService) DeleteTeamMapping(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) error {
	team, err := s.findTeam(ids[0])
	if err != nil {
		return err
	}

	var mapping models.TeamMapping
	result := s.DB.Where("id = ? AND team_id = ?", ids[1], team.ID).Find(&mapping)
	if result.Error != nil {
		logger.Error("Failed to find team mapping", zap.Error(result.Error))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeDeleteFailed)
	}
	if result.RowsAffected == 0 {
		return apierrors.New(http.StatusNotFound, apierrors.CodeTeamMappingNotFound)
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if deleteErr := sql.DeleteTeamMapping(tx, mapping); deleteErr != nil {
			return deleteErr
		}
		changes := map[string]models.ActivityChange{
			"mapping": {From: mapping.ProviderKey + ": " + mapping.ExternalGroup},
		}
		return outbox.AddActivities(tx, activity.NewTeamActivity(activity.TeamUpdated, user.UserID, team, "", changes))
	})
	if err != nil {
		logger.Error("Failed to delete team mapping", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeDeleteFailed)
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

func (s TeamService) findMember(
	db *gorm.DB,
	teamID uuid.UUID,
	userID uuid.UUID,
) (models.User, []models.TeamMember, error) {
	var user models.User
	var rows []models.TeamMember
	result := db.Where("id = ?", userID).Find(&user)
	if result.Error == nil && result.RowsAffected > 0 {
		result = db.Where("team_id = ? AND user_id = ?", teamID, userID).Find(&rows)
	}
	if result.Error != nil {
		return user, nil, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	if len(rows) == 0 {
		return user, nil, apierrors.New(http.StatusNotFound, apierrors.CodeTeamMemberNotFound)
	}
	return user, rows, nil
}

func (s TeamService) callerSharing(user models.UserClaims) (models.SharingConfiguration, error) {
	provider, ok := s.Providers[user.Provider]
	if !ok {
		return models.SharingConfiguration{}, apierrors.New(http.StatusBadRequest, apierrors.CodeUnknownUserProvider)
	}
	return provider.SharingOptions, nil
}
