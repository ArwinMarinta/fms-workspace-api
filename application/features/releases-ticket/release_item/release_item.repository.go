package release_item

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

type Filter struct {
	Search          string
	SourceID        int
	SprintID        int
	ReleaseStatusID int
	DeveloperID     int
	StartDate       string
	EndDate         string
	Page            int
	Limit           int
}

func (r *Repository) FindAll(
	filter Filter,
) ([]ReleaseItem, int64, error) {
	data := make([]ReleaseItem, 0)
	var total int64

	query := r.db.
		Model(&ReleaseItem{}).
		Joins(`
			INNER JOIN tickets
				ON tickets.id = release_items.ticket_id
				AND tickets.deleted_at IS NULL
		`)

	if search := strings.TrimSpace(filter.Search); search != "" {
		keyword := "%" + search + "%"

		query = query.Where(
			"(tickets.ticket_code ILIKE ? OR tickets.title ILIKE ?)",
			keyword,
			keyword,
		)
	}

	if filter.SourceID > 0 {
		query = query.Where(
			"tickets.source_id = ?", filter.SourceID,
		)
	}

	if filter.SprintID > 0 {
		query = query.Where(
			"tickets.sprint_id = ?", filter.SprintID,
		)
	}

	if filter.ReleaseStatusID > 0 {
		query = query.Where(
			"release_items.release_status_id = ?",
			filter.ReleaseStatusID,
		)
	}

	if filter.DeveloperID > 0 {
		query = query.Where(
			"tickets.developer_ids @> jsonb_build_array(CAST(? AS INTEGER))",
			filter.DeveloperID,
		)
	}

	if filter.StartDate != "" {
		query = query.Where(
			"release_items.release_date >= ?", filter.StartDate,
		)
	}

	if filter.EndDate != "" {
		query = query.Where(
			"release_items.release_date <= ?", filter.EndDate,
		)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("Ticket").
		Order("release_items.release_date DESC").
		Order("release_items.release_time DESC").
		Order("release_items.created_at DESC").
		Offset(offset).
		Limit(filter.Limit).
		Find(&data).Error

	return data, total, err
}

func (r *Repository) FindByID(
	id uuid.UUID,
) (*ReleaseItem, error) {
	var data ReleaseItem

	err := r.db.
		Preload("Ticket").
		First(&data, "id = ?", id).Error

	return &data, err
}

func (r *Repository) Create(data *ReleaseItem) error {
	return r.db.
		Omit("Ticket").
		Create(data).Error
}

func (r *Repository) Update(data *ReleaseItem) error {
	return r.db.
		Model(&ReleaseItem{}).
		Where("id = ?", data.ID).
		Select(
			"ReleaseDate",
			"ReleaseTime",
			"ReleaseTypeIDs",
			"ReleasedByID",
			"QAStatusID",
			"ReleaseStatusID",
			"Impact",
			"Remarks",
			"UpdatedAt",
		).
		Updates(data).Error
}

func (r *Repository) Delete(id uuid.UUID) error {
	result := r.db.Delete(
		&ReleaseItem{},
		"id = ?",
		id,
	)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
