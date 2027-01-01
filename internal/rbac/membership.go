package rbac

import (
	"github.com/safebucket/safebucket/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetBucketMembers(db *gorm.DB, bucketID uuid.UUID) ([]models.Membership, error) {
	var memberships []models.Membership
	err := db.Where("bucket_id = ?", bucketID).Preload("User").Find(&memberships).Error
	return memberships, err
}

func IsLastOwner(tx *gorm.DB, userID uuid.UUID, bucketID uuid.UUID) (bool, error) {
	var owners []models.Membership
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("bucket_id = ? AND \"group\" = ?", bucketID, models.GroupOwner).
		Order("id").
		Find(&owners).Error
	return len(owners) == 1 && owners[0].UserID == userID, err
}

func GetAccessibleBucketIDs(db *gorm.DB, userID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := db.Raw(`SELECT bucket_id FROM memberships WHERE user_id = ? AND deleted_at IS NULL
UNION
SELECT tb.bucket_id FROM team_members tm
JOIN team_buckets tb ON tb.team_id = tm.team_id
WHERE tm.user_id = ?`, userID, userID).Scan(&ids).Error
	return ids, err
}

func GetEffectiveGroup(db *gorm.DB, userID uuid.UUID, bucketID uuid.UUID) (models.Group, error) {
	var groups []string
	err := db.Raw(`SELECT "group" FROM memberships
WHERE user_id = ? AND bucket_id = ? AND deleted_at IS NULL
UNION ALL
SELECT tb."group" FROM team_members tm
JOIN team_buckets tb ON tb.team_id = tm.team_id
WHERE tm.user_id = ? AND tb.bucket_id = ?`, userID, bucketID, userID, bucketID).Scan(&groups).Error
	if err != nil {
		return "", err
	}

	var best models.Group
	for _, group := range groups {
		if groupRank(models.Group(group)) > groupRank(best) {
			best = models.Group(group)
		}
	}
	return best, nil
}

func CreateMembership(db *gorm.DB, userID uuid.UUID, bucketID uuid.UUID, group models.Group) error {
	membership := models.Membership{
		UserID:   userID,
		BucketID: bucketID,
		Group:    group,
	}
	return db.Create(&membership).Error
}

func UpdateMembership(
	db *gorm.DB,
	userID uuid.UUID,
	bucketID uuid.UUID,
	newGroup models.Group,
) error {
	return db.Model(&models.Membership{}).
		Where("user_id = ? AND bucket_id = ?", userID, bucketID).
		Update("group", newGroup).Error
}

func DeleteMembership(db *gorm.DB, userID uuid.UUID, bucketID uuid.UUID) error {
	return db.Where("user_id = ? AND bucket_id = ?", userID, bucketID).
		Delete(&models.Membership{}).Error
}

func HasBucketAccess(
	db *gorm.DB,
	userID uuid.UUID,
	bucketID uuid.UUID,
	requiredGroup models.Group,
) (bool, error) {
	group, err := GetEffectiveGroup(db, userID, bucketID)
	if err != nil {
		return false, err
	}
	if group == "" {
		return false, nil
	}
	return HasGroup(group, requiredGroup), nil
}
