package ticket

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

func (r *Repository) FindByID(id uuid.UUID) (*Ticket, error) {
	var data Ticket

	err := r.db.First(&data, "id = ?", id).Error

	return &data, err
}

func (r *Repository) FindByCode(
	code string,
	sourceID int,
) (*Ticket, error) {
	var data Ticket

	err := r.db.
		Where("ticket_code = ? AND source_id = ?", code, sourceID).
		First(&data).Error

	return &data, err
}

func (r *Repository) Create(data *Ticket) error {
	return r.db.Create(data).Error
}

func (r *Repository) Update(data *Ticket) error {
	return r.db.
		Model(&Ticket{}).
		Where("id = ?", data.ID).
		Select(
			"TicketCode",
			"Title",
			"SourceID",
			"SprintID",
			"ModuleIDs",
			"DeveloperIDs",
			"TicketLink",
			"FeatureDescription",
			"Background",
			"UpdatedAt",
		).
		Updates(data).Error
}
