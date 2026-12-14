package custodian_request

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByTicketID(
	ticketID uuid.UUID,
) (*CustodianRequest, error) {
	var data CustodianRequest

	err := r.db.
		Where("ticket_id = ?", ticketID).
		First(&data).Error

	return &data, err
}

func (r *Repository) Upsert(
	data *CustodianRequest,
) error {
	return r.db.
		Omit("Ticket").
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "ticket_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"priority_id",
				"request_to_id",
				"request_via_id",
				"updated_at",
			}),
		}).
		Create(data).Error
}
