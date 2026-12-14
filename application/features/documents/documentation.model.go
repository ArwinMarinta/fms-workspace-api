package documents

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Documentation struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	CategoryID int `gorm:"not null;index" json:"category_id"`

	SourceID *int `gorm:"index" json:"source_id"`

	Title string `gorm:"type:varchar(255);not null" json:"title"`

	DocumentURL string `gorm:"type:text;not null" json:"document_url"`

	Description string `gorm:"type:text" json:"description"`

	Tags []string `gorm:"serializer:json;type:jsonb" json:"tags"`

	IsFavorite bool `gorm:"not null" json:"is_favorite"`

	IsActive bool `gorm:"not null" json:"is_active"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"created_by_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Documentation) TableName() string {
	return "documentations"
}

func (d *Documentation) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}

	return nil
}
