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

type TeamBody struct {
	Name        string  `json:"name"        validate:"required,max=100"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
}

type TeamMemberBody struct {
	Email       string `json:"email"        validate:"required,email,max=254"`
	ProviderKey string `json:"provider_key" validate:"required,max=255"`
}

func (b *TeamMemberBody) NormalizeEmail() {
	b.Email = NormalizeEmail(b.Email)
}

type TeamMemberUpdateBody struct {
	TeamRole TeamRole `json:"team_role" validate:"required,oneof=owner member"`
}

type TeamMappingBody struct {
	ProviderKey   string `json:"provider_key"   validate:"required,max=255"`
	ExternalGroup string `json:"external_group" validate:"required,max=255"`
}

type BucketTeamBody struct {
	TeamID uuid.UUID `json:"team_id" validate:"required"`
	Group  Group     `json:"group"   validate:"required,oneof=owner contributor viewer"`
}

type BucketTeamUpdateBody struct {
	Group Group `json:"group" validate:"required,oneof=owner contributor viewer"`
}

type TeamResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	CurrentUserRole TeamRole  `json:"current_user_role,omitempty"`
	MemberCount     *int64    `json:"member_count,omitempty"`
	BucketCount     *int64    `json:"bucket_count,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type TeamMemberResponse struct {
	ID          uuid.UUID    `json:"id"`
	FirstName   string       `json:"first_name"`
	LastName    string       `json:"last_name"`
	Email       string       `json:"email"`
	ProviderKey string       `json:"provider_key"`
	TeamRole    TeamRole     `json:"team_role"`
	Sources     []TeamSource `json:"sources"`
}

type TeamMappingResponse struct {
	ID                 uuid.UUID `json:"id"`
	ProviderKey        string    `json:"provider_key"`
	ExternalGroup      string    `json:"external_group"`
	ProviderConfigured bool      `json:"provider_configured"`
	CreatedAt          time.Time `json:"created_at"`
}

type TeamBucketResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Group Group     `json:"group"`
}

type BucketTeamResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Group           Group     `json:"group"`
	CurrentUserRole TeamRole  `json:"current_user_role,omitempty"`
}
