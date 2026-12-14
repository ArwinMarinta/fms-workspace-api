package feature_historical_revision

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FeatureHistoricalRevision struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	FeatureHistoricalID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:ux_feature_version" json:"feature_historical_id"`

	Version uint `gorm:"not null;uniqueIndex:ux_feature_version" json:"version"`

	Title string `gorm:"size:255;not null" json:"title"`

	Description string `gorm:"type:text;not null" json:"description"`

	ChangeSummary string `gorm:"type:text" json:"change_summary"`

	Reason string `gorm:"type:text" json:"reason"`

	RequesterTypeID uint `gorm:"not null" json:"requester_type_id"`

	RequesterName string `gorm:"size:255" json:"requester_name"`

	RequestDate *time.Time `gorm:"type:date" json:"request_date"`

	TicketID *uuid.UUID `gorm:"type:uuid;index" json:"ticket_id"`

	ReferenceURL string `gorm:"type:text" json:"reference_url"`

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
}

func (FeatureHistoricalRevision) TableName() string {
	return "feature_historical_revisions"
}

func (r *FeatureHistoricalRevision) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}

	return nil
}