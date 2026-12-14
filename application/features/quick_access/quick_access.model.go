package quick_access

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuickAccessTool struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	CategoryID int `gorm:"not null;index" json:"category_id"`

	Name string `gorm:"type:varchar(255);not null" json:"name"`

	URL string `gorm:"type:text;not null" json:"url"`

	Description string `gorm:"type:text" json:"description"`

	Icon string `gorm:"type:varchar(100)" json:"icon"`

	SortOrder int `gorm:"not null;default:0" json:"sort_order"`

	IsFavorite bool `gorm:"not null" json:"is_favorite"`

	IsActive bool `gorm:"not null" json:"is_active"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"created_by_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (QuickAccessTool) TableName() string {
	return "quick_access_tools"
}

func (q *QuickAccessTool) BeforeCreate(tx *gorm.DB) error {
	if q.ID == uuid.Nil {
		q.ID = uuid.New()
	}

	return nil
}
