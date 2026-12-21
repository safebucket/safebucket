package rbac

import (
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetTeamRole(db *gorm.DB, userID uuid.UUID, teamID uuid.UUID) (models.TeamRole, error) {
	var roles []string
	err := db.Model(&models.TeamMember{}).
		Where("user_id = ? AND team_id = ?", userID, teamID).
		Pluck("role", &roles).Error
	if err != nil {
		return "", err
	}

	var role models.TeamRole
	for _, r := range roles {
		if models.TeamRole(r) == models.TeamRoleOwner {
			return models.TeamRoleOwner, nil
		}
		role = models.TeamRoleMember
	}
	return role, nil
}

func HasTeamRole(role models.TeamRole, required models.TeamRole) bool {
	if role == "" {
		return false
	}
	return required != models.TeamRoleOwner || role == models.TeamRoleOwner
}
