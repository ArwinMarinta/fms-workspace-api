package release_repository

import (
	"time"

	"fms-workspace-api/application/features/releases-ticket/release_item"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReleaseRepository struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	ReleaseItemID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_release_repository" json:"release_item_id"`

	ReleaseItem release_item.ReleaseItem `gorm:"foreignKey:ReleaseItemID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`

	RepositoryID int `gorm:"not null;uniqueIndex:uq_release_repository" json:"repository_id"`

	Tags []string `gorm:"serializer:json;type:jsonb;not null" json:"tags"`

	MergeRequests []string `gorm:"serializer:json;type:jsonb;not null" json:"merge_requests"`

	ReleaseStatusID *int `json:"release_status_id"`

	Remarks string `gorm:"type:text" json:"remarks"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}

func (ReleaseRepository) TableName() string {
	return "release_repositories"
}

func (r *ReleaseRepository) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}

	return nil
}
