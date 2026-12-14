package weekly_storage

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

func (r *Repository) FindAll(
	request WeeklyStorageQuery,
) ([]WeeklyStorage, int64, error) {
	data := make([]WeeklyStorage, 0)
	var total int64

	query := r.db.Model(&WeeklyStorage{})

	if request.WeekID > 0 {
		query = query.Where("week_id = ?", request.WeekID)
	}

	if request.Year > 0 {
		query = query.Where(
			"week_id BETWEEN ? AND ?",
			request.Year*100+1,
			request.Year*100+53,
		)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (request.Page - 1) * request.Limit

	err := query.
		Order("week_id DESC").
		Offset(offset).
		Limit(request.Limit).
		Find(&data).Error

	return data, total, err
}

func (r *Repository) FindByID(id uuid.UUID) (*WeeklyStorage, error) {
	var data WeeklyStorage

	err := r.db.
		First(&data, "id = ?", id).
		Error

	return &data, err
}

func (r *Repository) FindByIDForUpdate(
	id uuid.UUID,
) (*WeeklyStorage, error) {
	var data WeeklyStorage

	err := r.db.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&data, "id = ?", id).
		Error

	return &data, err
}

func (r *Repository) FindByWeekID(
	weekID int,
) (*WeeklyStorage, error) {
	var data WeeklyStorage

	err := r.db.
		First(&data, "week_id = ?", weekID).
		Error

	return &data, err
}

func (r *Repository) FindLatest() (*WeeklyStorage, error) {
	var data WeeklyStorage

	err := r.db.
		Order("week_id DESC").
		First(&data).
		Error

	return &data, err
}

func (r *Repository) Create(data *WeeklyStorage) error {
	return r.db.Create(data).Error
}

func (r *Repository) Update(data *WeeklyStorage) error {
	result := r.db.
		Model(data).
		Select("Notes").
		Updates(data)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *Repository) Delete(id uuid.UUID) error {
	result := r.db.Delete(
		&WeeklyStorage{},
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
