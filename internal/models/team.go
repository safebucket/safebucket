package models

import (
	"time"

	"github.com/google/uuid"
)

type TeamSource string

const (
	TeamSourceManual TeamSource = "manual"
	TeamSourceIDP    TeamSource = "idp"
)

type TeamRole string

const (
	TeamRoleOwner  TeamRole = "owner"
	TeamRoleMember TeamRole = "member"
)

type Team struct {
	ID          uuid.UUID `gorm:"default:(-)"`
	Name        string    `gorm:"not null"`
	Description string    `gorm:"not null;default:''"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TeamMember struct {
	UserID      uuid.UUID  `gorm:"primaryKey"`
	TeamID      uuid.UUID  `gorm:"primaryKey"`
	Source      TeamSource `gorm:"primaryKey"`
	ProviderKey string     `gorm:"not null;default:''"`
	Role        TeamRole   `gorm:"not null;default:'member'"`
	CreatedAt   time.Time
}

type TeamBucket struct {
	TeamID    uuid.UUID `gorm:"primaryKey"`
	BucketID  uuid.UUID `gorm:"primaryKey"`
	Group     Group     `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TeamMapping struct {
	ID            uuid.UUID `gorm:"default:(-)"`
	TeamID        uuid.UUID `gorm:"not null"`
	ProviderKey   string    `gorm:"not null"`
	ExternalGroup string    `gorm:"not null"`
	CreatedAt     time.Time
}
