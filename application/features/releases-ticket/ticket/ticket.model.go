package ticket

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Ticket struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	TicketCode string `gorm:"type:varchar(100);not null;uniqueIndex:uq_ticket_source" json:"ticket_code"`

	Title string `gorm:"type:text;not null" json:"title"`

	SourceID int `gorm:"not null;uniqueIndex:uq_ticket_source" json:"source_id"`

	SprintID *int `gorm:"index" json:"sprint_id"`

	ModuleIDs []int `gorm:"serializer:json;type:jsonb;not null" json:"module_ids"`

	DeveloperIDs []int `gorm:"serializer:json;type:jsonb;not null" json:"developer_ids"`

	TicketLink string `gorm:"type:text" json:"ticket_link"`

	FeatureDescription string `gorm:"type:text" json:"feature_description"`

	Background string `gorm:"type:text" json:"background"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Ticket) TableName() string {
	return "tickets"
}

func (t *Ticket) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}

	return nil
}
