package quick_access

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

func (r *Repository) FindAll(
	request Query,
) ([]QuickAccessTool, int64, error) {
	data := make([]QuickAccessTool, 0)
	var total int64

	query := r.db.Model(&QuickAccessTool{})

	if search := strings.TrimSpace(request.Search); search != "" {
		keyword := "%" + search + "%"

		query = query.Where(`
			(
				name ILIKE ?
				OR description ILIKE ?
				OR url ILIKE ?
			)
		`, keyword, keyword, keyword)
	}

	if request.CategoryID > 0 {
		query = query.Where(
			"category_id = ?",
			request.CategoryID,
		)
	}

	if request.IsFavorite != nil {
		query = query.Where(
			"is_favorite = ?",
			*request.IsFavorite,
		)
	}

	if request.IsActive != nil {
		query = query.Where(
			"is_active = ?",
			*request.IsActive,
		)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (request.Page - 1) * request.Limit

	err := query.
		Order("is_favorite DESC").
		Order("sort_order ASC").
		Order("name ASC").
		Order("id ASC").
		Offset(offset).
		Limit(request.Limit).
		Find(&data).Error

	return data, total, err
}

func (r *Repository) FindByID(
	id uuid.UUID,
) (*QuickAccessTool, error) {
	var data QuickAccessTool

	err := r.db.
		First(&data, "id = ?", id).
		Error

	return &data, err
}

func (r *Repository) Create(data *QuickAccessTool) error {
	return r.db.Create(data).Error
}

func (r *Repository) Update(data *QuickAccessTool) error {
	result := r.db.
		Model(data).
		Select(
			"CategoryID",
			"Name",
			"URL",
			"Description",
			"Icon",
			"SortOrder",
			"IsFavorite",
			"IsActive",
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

func (r *Repository) UpdateFavorite(
	id uuid.UUID,
	isFavorite bool,
) error {
	result := r.db.
		Model(&QuickAccessTool{}).
		Where("id = ?", id).
		Update("is_favorite", isFavorite)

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
		&QuickAccessTool{},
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
