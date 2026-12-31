package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RoleGuest Role = "guest"
)

type User struct {
	ID             uuid.UUID      `gorm:"default:(-)"           json:"id"`
	FirstName      string         `gorm:"default:null"          json:"first_name"`
	LastName       string         `gorm:"default:null"          json:"last_name"`
	Email          string         `gorm:"not null;default:null" json:"email"`
	HashedPassword string         `gorm:"default:null"          json:"-"`
	ProviderType   ProviderType   `gorm:"-"                     json:"provider_type"`
	Role           Role           `gorm:"not null"              json:"role"`
	CreatedAt      time.Time      `                             json:"created_at"`
	UpdatedAt      time.Time      `                             json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"                 json:"-"`
	MFADevices     []MFADevice    `gorm:"foreignKey:UserID"     json:"-"`
	Identities     []UserIdentity `gorm:"foreignKey:UserID"     json:"-"`
}

type UserIdentity struct {
	ID           uuid.UUID    `gorm:"default:(-)"`
	UserID       uuid.UUID    `gorm:"not null"`
	ProviderKey  string       `gorm:"not null"`
	ProviderType ProviderType `gorm:"not null"`
	Issuer       string       `gorm:"not null"`
	Subject      string       `gorm:"default:null"`
	CreatedAt    time.Time
}

type UserListItem struct {
	ID           uuid.UUID    `json:"id"`
	FirstName    string       `json:"first_name"`
	LastName     string       `json:"last_name"`
	Email        string       `json:"email"`
	ProviderType ProviderType `json:"provider_type"`
	Role         Role         `json:"role"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	MFAEnabled   bool         `json:"mfa_enabled"`
}

func (u *User) BeforeSave(_ *gorm.DB) error {
	u.Email = NormalizeEmail(u.Email)
	return nil
}

// Provider requires Identities to be preloaded.
func (u *User) Provider() ProviderType {
	if len(u.Identities) == 0 {
		return LocalProviderType
	}
	return u.Identities[0].ProviderType
}

func (u *User) HasMFAEnabled() bool {
	for _, d := range u.MFADevices {
		if d.IsVerified {
			return true
		}
	}
	return false
}

func (u *User) GetVerifiedDevices() []MFADevice {
	var verified []MFADevice
	for _, d := range u.MFADevices {
		if d.IsVerified {
			verified = append(verified, d)
		}
	}
	return verified
}

func (u *User) GetDefaultDevice() *MFADevice {
	for i := range u.MFADevices {
		if u.MFADevices[i].IsDefault && u.MFADevices[i].IsVerified {
			return &u.MFADevices[i]
		}
	}
	return nil
}

type UserInfo struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
}

func (u *User) ToActivity() UserInfo {
	return UserInfo{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
	}
}

type UserCreateBody struct {
	FirstName string `json:"first_name" validate:"omitempty,max=100"`
	LastName  string `json:"last_name"  validate:"omitempty,max=100"`
	Email     string `json:"email"      validate:"required,omitempty,email,max=254"`
	Password  string `json:"password"   validate:"required,min=8,max=72"`
}

func (b *UserCreateBody) NormalizeEmail() { b.Email = NormalizeEmail(b.Email) }

type UserUpdateBody struct {
	FirstName   string `json:"first_name"   validate:"omitempty,max=100"`
	LastName    string `json:"last_name"    validate:"omitempty,max=100"`
	OldPassword string `json:"old_password" validate:"omitempty,required_with=NewPassword,max=72"`
	NewPassword string `json:"new_password" validate:"omitempty,min=8,max=72"`
}

type UserSearchQueryParams struct {
	Search string `json:"search" validate:"required,min=3,max=254"`
}

type UserSearchResult struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

type UserStatsResponse struct {
	TotalFiles   int `json:"total_files"`
	TotalBuckets int `json:"total_buckets"`
}
