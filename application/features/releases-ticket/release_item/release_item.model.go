package release_item

import (
	"time"

	"fms-workspace-api/application/features/releases-ticket/ticket"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReleaseItem struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	TicketID uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`

	Ticket ticket.Ticket `gorm:"foreignKey:TicketID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"ticket,omitempty"`

	ReleaseDate string `gorm:"type:date;not null;index" json:"release_date"`

	ReleaseTime string `gorm:"type:varchar(5)" json:"release_time"`

	ReleaseTypeIDs []int `gorm:"serializer:json;type:jsonb;not null" json:"release_type_ids"`

	ReleasedByID int `gorm:"not null;index" json:"released_by_id"`

	QAStatusID *int `gorm:"index" json:"qa_status_id"`

	ReleaseStatusID int `gorm:"not null;index" json:"release_status_id"`

	Impact string `gorm:"type:text" json:"impact"`

	Remarks string `gorm:"type:text" json:"remarks"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"created_by_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ReleaseItem) TableName() string {
	return "release_items"
}

func (r *ReleaseItem) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}

	return nil
}
