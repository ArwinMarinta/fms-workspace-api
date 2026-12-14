package weekly_storage

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WeeklyStorage struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	WeekID int `gorm:"not null;uniqueIndex:uq_weekly_storage_week,where:deleted_at IS NULL" json:"week_id"`

	Notes string `gorm:"type:text" json:"notes"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"created_by_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (WeeklyStorage) TableName() string {
	return "weekly_storages"
}

func (w *WeeklyStorage) BeforeCreate(tx *gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}

	return nil
}
