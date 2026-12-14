package digitech_review

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByTicketID(
	ticketID uuid.UUID,
) ([]DigitechReview, error) {
	data := make([]DigitechReview, 0)

	err := r.db.
		Where("ticket_id = ?", ticketID).
		Order("review_date DESC NULLS LAST").
		Order("created_at DESC").
		Find(&data).Error

	return data, err
}

func (r *Repository) Create(
	data *DigitechReview,
) error {
	return r.db.
		Omit("Ticket").
		Create(data).Error
}

func (r *Repository) Update(
	data *DigitechReview,
) error {
	result := r.db.
		Model(&DigitechReview{}).
		Where(
			"id = ? AND ticket_id = ?",
			data.ID,
			data.TicketID,
		).
		Select(
			"ReviewDate",
			"ReviewerID",
			"ReviewStatusID",
			"Feedback",
			"UpdatedAt",
		).
		Updates(data)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
