package custodian_request

import (
	"time"

	"fms-workspace-api/application/features/releases-ticket/ticket"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustodianRequest struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	TicketID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"ticket_id"`

	Ticket ticket.Ticket `gorm:"foreignKey:TicketID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`

	PriorityID *int `json:"priority_id"`

	RequestToID *int `json:"request_to_id"`

	RequestViaID *int `json:"request_via_id"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}

func (CustodianRequest) TableName() string {
	return "custodian_requests"
}

func (c *CustodianRequest) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}

	return nil
}
