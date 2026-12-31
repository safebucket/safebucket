package rbac

import (
	"slices"

	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetTeamRole(db *gorm.DB, userID uuid.UUID, teamID uuid.UUID) (models.TeamRole, error) {
	var roles []models.TeamRole
	err := db.Model(&models.TeamMember{}).
		Where("user_id = ? AND team_id = ?", userID, teamID).
		Pluck("role", &roles).Error
	if err != nil {
		return "", err
	}

	if slices.Contains(roles, models.TeamRoleOwner) {
		return models.TeamRoleOwner, nil
	}
	if len(roles) > 0 {
		return models.TeamRoleMember, nil
	}
	return "", nil
}

func HasTeamRole(role models.TeamRole, required models.TeamRole) bool {
	if role == "" {
		return false
	}
	return required != models.TeamRoleOwner || role == models.TeamRoleOwner
}
