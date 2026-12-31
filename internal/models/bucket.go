package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Bucket struct {
	ID          uuid.UUID      `gorm:"default:(-)"           json:"id"`
	Name        string         `gorm:"not null;default:null" json:"name"        validate:"required"`
	Description string         `gorm:"not null;default:''"   json:"description"`
	Files       []File         `                             json:"files"`
	Folders     []Folder       `                             json:"folders"`
	CreatedAt   time.Time      `                             json:"created_at"`
	CreatedBy   uuid.UUID      `gorm:"not null"              json:"-"`
	UpdatedAt   time.Time      `                             json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index"                 json:"deleted_at"`

	CurrentUserGroup Group `gorm:"-" json:"current_user_group,omitempty"`
}

type BucketActivity struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func (b *Bucket) ToActivity() BucketActivity {
	return BucketActivity{
		ID:   b.ID,
		Name: b.Name,
	}
}

type BucketCreateUpdateBody struct {
	Name        string  `json:"name"        validate:"required,max=100"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
}

type BucketTrashBody struct {
	FolderIDs []uuid.UUID `json:"folder_ids" validate:"omitempty,max=100,dive,uuid"`
	FileIDs   []uuid.UUID `json:"file_ids"   validate:"omitempty,max=100,dive,uuid"`
}

type AdminBucketListItem struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Creator     UserInfo  `json:"creator"`
	MemberCount int64     `json:"member_count"`
	TeamCount   int64     `json:"team_count"`
	FileCount   int64     `json:"file_count"`
	Size        int64     `json:"size"`
}
