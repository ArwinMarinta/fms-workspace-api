package weekly_storage_item

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WeeklyStorageItem struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	WeeklyStorageID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_weekly_storage_item" json:"weekly_storage_id"`

	StorageID int `gorm:"not null;index;uniqueIndex:uq_weekly_storage_item" json:"storage_id"`

	TotalGB float64 `gorm:"type:numeric(16,3);not null" json:"total_gb"`

	UsedGB float64 `gorm:"type:numeric(16,3);not null" json:"used_gb"`

	AvailableGB float64 `gorm:"type:numeric(16,3);not null" json:"available_gb"`

	Remarks string `gorm:"type:text" json:"remarks"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}

func (WeeklyStorageItem) TableName() string {
	return "weekly_storage_items"
}

func (w *WeeklyStorageItem) BeforeCreate(tx *gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}

	return nil
}
