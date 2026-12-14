package feature_historical

import (
	"time"

	"fms-workspace-api/application/features/feature_historical_revision"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FeatureHistorical struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	SourceID uint `gorm:"not null;index" json:"source_id"`
	ModuleID uint `gorm:"not null;index" json:"module_id"`

	Name string `gorm:"size:255;not null" json:"name"`

	CurrentVersion uint `gorm:"not null;default:1" json:"current_version"`

	IsActive bool `gorm:"not null;default:true" json:"is_active"`

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
	UpdatedBy uuid.UUID `gorm:"type:uuid;not null" json:"updated_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Revisions []feature_historical_revision.FeatureHistoricalRevision `gorm:"foreignKey:FeatureHistoricalID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
}

func (FeatureHistorical) TableName() string {
	return "feature_historicals"
}

func (f *FeatureHistorical) BeforeCreate(tx *gorm.DB) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}

	return nil
}