package digitech_review

import (
	"time"

	"fms-workspace-api/application/features/releases-ticket/ticket"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DigitechReview struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	TicketID uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`

	Ticket ticket.Ticket `gorm:"foreignKey:TicketID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`

	ReviewDate *string `gorm:"type:date" json:"review_date"`

	ReviewerID *int `json:"reviewer_id"`

	ReviewStatusID *int `json:"review_status_id"`

	Feedback string `gorm:"type:text" json:"feedback"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DigitechReview) TableName() string {
	return "digitech_reviews"
}

func (d *DigitechReview) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}

	return nil
}
