package sql

import (
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func DeleteTeam(tx *gorm.DB, teamID uuid.UUID) error {
	var mappings []models.TeamMapping
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("team_id = ?", teamID).
		Order("id").
		Find(&mappings).
		Error; err != nil {
		return err
	}

	for _, model := range []any{&models.TeamMapping{}, &models.TeamMember{}, &models.TeamBucket{}} {
		if err := tx.Where("team_id = ?", teamID).Delete(model).Error; err != nil {
			return err
		}
	}
	return tx.Where("id = ?", teamID).Delete(&models.Team{}).Error
}

func DeleteTeamMapping(tx *gorm.DB, mapping models.TeamMapping) error {
	if err := tx.Delete(&mapping).Error; err != nil {
		return err
	}
	return tx.Where("team_id = ? AND source = ? AND provider_key = ?",
		mapping.TeamID, models.TeamSourceIDP, mapping.ProviderKey).
		Delete(&models.TeamMember{}).Error
}
