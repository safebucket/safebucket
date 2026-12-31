package services

import (
	"net/http"

	"github.com/safebucket/safebucket/internal/activity"
	"github.com/safebucket/safebucket/internal/configuration"
	apierrors "github.com/safebucket/safebucket/internal/errors"
	"github.com/safebucket/safebucket/internal/handlers"
	"github.com/safebucket/safebucket/internal/helpers"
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

type BucketTeamService struct {
	DB        *gorm.DB
	Providers configuration.Providers
}

func (s BucketTeamService) Routes() chi.Router {
	r := chi.NewRouter()

	r.With(m.AuthorizeGroup(s.DB, models.GroupViewer, 0)).
		Get("/", handlers.GetListHandler(s.GetBucketTeams))

	owners := r.With(m.AuthorizeRole(models.RoleUser), m.AuthorizeGroup(s.DB, models.GroupOwner, 0))

	owners.Get("/available", handlers.GetListHandler(s.GetAvailableTeams))

	owners.With(m.Validate[models.BucketTeamBody]).
		Post("/", handlers.BodyHandler(s.AddBucketTeam))

	owners.With(m.Validate[models.BucketTeamUpdateBody]).
		Patch("/{id1}", handlers.BodyHandler(s.UpdateBucketTeam))

	r.With(m.AuthorizeGroup(s.DB, models.GroupOwner, 0)).
		Delete("/{id1}", handlers.DeleteHandler(s.DeleteBucketTeam))

	return r
}

func (s BucketTeamService) GetBucketTeams(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
) []models.BucketTeamResponse {
	teams := []models.BucketTeamResponse{}
	err := s.DB.Raw(`SELECT t.id, t.name, tb."group",
(SELECT MAX(role) FROM team_members WHERE team_id = t.id AND user_id = ?) AS current_user_role
FROM team_buckets tb
JOIN teams t ON t.id = tb.team_id
WHERE tb.bucket_id = ?
ORDER BY t.name`, user.UserID, ids[0]).Scan(&teams).Error
	if err != nil {
		logger.Error("Failed to list bucket teams", zap.Error(err))
		return []models.BucketTeamResponse{}
	}
	return teams
}

func (s BucketTeamService) GetAvailableTeams(
	logger *zap.Logger,
	_ models.UserClaims,
	ids uuid.UUIDs,
) []models.TeamResponse {
	teams := []models.TeamResponse{}
	err := s.DB.Model(&models.Team{}).
		Select("teams.*, (SELECT COUNT(DISTINCT user_id) FROM team_members WHERE team_id = teams.id) AS member_count").
		Where("id NOT IN (SELECT team_id FROM team_buckets WHERE bucket_id = ?)", ids[0]).
		Order("name").
		Scan(&teams).Error
	if err != nil {
		logger.Error("Failed to list available teams", zap.Error(err))
		return []models.TeamResponse{}
	}
	return teams
}

func (s BucketTeamService) AddBucketTeam(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.BucketTeamBody,
) error {
	bucket, err := s.findBucket(ids[0])
	if err != nil {
		return err
	}
	team, err := TeamService{DB: s.DB}.findTeam(body.TeamID)
	if err != nil {
		return err
	}
	if err = s.checkMembersSharing(user, team.ID); err != nil {
		return err
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		grant := models.TeamBucket{TeamID: team.ID, BucketID: bucket.ID, Group: body.Group}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&grant)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return apierrors.New(http.StatusConflict, apierrors.CodeTeamBucketExists)
		}
		changes := map[string]models.ActivityChange{"group": {To: string(body.Group)}}
		return outbox.AddActivities(tx,
			activity.NewBucketTeamActivity(activity.BucketTeamCreated, user.UserID, bucket, team, changes))
	})
	if err != nil {
		logger.Error("Failed to add team to bucket", zap.Error(err))
		return apierrors.OrNew(err, http.StatusInternalServerError, apierrors.CodeCreateFailed)
	}
	return nil
}

func (s BucketTeamService) UpdateBucketTeam(
	logger *zap.Logger,
	user models.UserClaims,
	ids uuid.UUIDs,
	body models.BucketTeamUpdateBody,
) error {
	bucket, team, grant, err := s.findGrant(ids[0], ids[1])
	if err != nil {
		return err
	}
	if grant.Group == body.Group {
		return nil
	}
	if rbac.HasGroup(body.Group, grant.Group) {
		if err = s.checkMembersSharing(user, team.ID); err != nil {
			return err
		}
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if updateErr := tx.Model(&models.TeamBucket{}).
			Where("team_id = ? AND bucket_id = ?", team.ID, bucket.ID).
			Update("group", body.Group).Error; updateErr != nil {
			return updateErr
		}
		changes := map[string]models.ActivityChange{"group": {From: string(grant.Group), To: string(body.Group)}}
		return outbox.AddActivities(tx,
			activity.NewBucketTeamActivity(activity.BucketTeamUpdated, user.UserID, bucket, team, changes))
	})
	if err != nil {
		logger.Error("Failed to update team role on bucket", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeUpdateFailed)
	}
	return nil
}

func (s BucketTeamService) DeleteBucketTeam(logger *zap.Logger, user models.UserClaims, ids uuid.UUIDs) error {
	bucket, team, grant, err := s.findGrant(ids[0], ids[1])
	if err != nil {
		return err
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if deleteErr := tx.Where("team_id = ? AND bucket_id = ?", team.ID, bucket.ID).
			Delete(&models.TeamBucket{}).Error; deleteErr != nil {
			return deleteErr
		}
		changes := map[string]models.ActivityChange{"group": {From: string(grant.Group)}}
		return outbox.AddActivities(tx,
			activity.NewBucketTeamActivity(activity.BucketTeamDeleted, user.UserID, bucket, team, changes))
	})
	if err != nil {
		logger.Error("Failed to remove team from bucket", zap.Error(err))
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeDeleteFailed)
	}
	return nil
}

func (s BucketTeamService) findBucket(bucketID uuid.UUID) (models.Bucket, error) {
	var bucket models.Bucket
	result := s.DB.Where("id = ?", bucketID).Find(&bucket)
	if result.Error != nil {
		return bucket, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	if result.RowsAffected == 0 {
		return bucket, apierrors.New(http.StatusNotFound, apierrors.CodeBucketNotFound)
	}
	return bucket, nil
}

func (s BucketTeamService) findGrant(
	bucketID uuid.UUID,
	teamID uuid.UUID,
) (models.Bucket, models.Team, models.TeamBucket, error) {
	var team models.Team
	var grant models.TeamBucket
	bucket, err := s.findBucket(bucketID)
	if err != nil {
		return bucket, team, grant, err
	}

	result := s.DB.Where("team_id = ? AND bucket_id = ?", teamID, bucketID).Find(&grant)
	if result.Error == nil && result.RowsAffected > 0 {
		result = s.DB.Where("id = ?", teamID).Find(&team)
	}
	if result.Error != nil {
		return bucket, team, grant, apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	if result.RowsAffected == 0 {
		return bucket, team, grant, apierrors.New(http.StatusNotFound, apierrors.CodeTeamBucketNotFound)
	}
	return bucket, team, grant, nil
}

func (s BucketTeamService) checkMembersSharing(user models.UserClaims, teamID uuid.UUID) error {
	sharing, err := TeamService{Providers: s.Providers}.callerSharing(user)
	if err != nil {
		return err
	}

	var emails []string
	err = s.DB.Model(&models.User{}).
		Distinct("users.email").
		Joins("JOIN team_members tm ON tm.user_id = users.id").
		Where("tm.team_id = ?", teamID).
		Pluck("users.email", &emails).Error
	if err != nil {
		return apierrors.New(http.StatusInternalServerError, apierrors.CodeInternalServerError)
	}
	return helpers.CheckSharing(sharing, emails...)
}
