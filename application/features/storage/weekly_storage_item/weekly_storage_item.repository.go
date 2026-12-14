package weekly_storage_item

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

type PreviousStorageItem struct {
	WeeklyStorageItem

	WeekID int `json:"week_id"`
}

type StorageHistoryItem struct {
	WeeklyStorageItem

	WeekID int `json:"week_id"`
}

func (r *Repository) FindByWeeklyStorageID(
	weeklyStorageID uuid.UUID,
) ([]WeeklyStorageItem, error) {
	data := make([]WeeklyStorageItem, 0)

	err := r.db.
		Where("weekly_storage_id = ?", weeklyStorageID).
		Order("storage_id ASC").
		Find(&data).Error

	return data, err
}

func (r *Repository) FindByWeeklyStorageIDs(
	ids []uuid.UUID,
) ([]WeeklyStorageItem, error) {
	data := make([]WeeklyStorageItem, 0)

	if len(ids) == 0 {
		return data, nil
	}

	err := r.db.
		Where("weekly_storage_id IN ?", ids).
		Order("storage_id ASC").
		Find(&data).Error

	return data, err
}

func (r *Repository) FindPrevious(
	storageID int,
	weekID int,
) (*PreviousStorageItem, error) {
	var data PreviousStorageItem

	err := r.db.
		Table("weekly_storage_items AS wsi").
		Select("wsi.*, ws.week_id").
		Joins(`
			INNER JOIN weekly_storages ws
				ON ws.id = wsi.weekly_storage_id
		`).
		Where("ws.deleted_at IS NULL").
		Where("wsi.storage_id = ?", storageID).
		Where("ws.week_id < ?", weekID).
		Order("ws.week_id DESC").
		Take(&data).Error

	return &data, err
}

func (r *Repository) FindHistory(
	storageID int,
) ([]StorageHistoryItem, error) {
	data := make([]StorageHistoryItem, 0)

	query := r.db.
		Table("weekly_storage_items AS wsi").
		Select("wsi.*, ws.week_id").
		Joins(`
			INNER JOIN weekly_storages ws
				ON ws.id = wsi.weekly_storage_id
		`).
		Where("ws.deleted_at IS NULL")

	if storageID > 0 {
		query = query.Where("wsi.storage_id = ?", storageID)
	}

	err := query.
		Order("ws.week_id ASC").
		Order("wsi.storage_id ASC").
		Find(&data).Error

	return data, err
}

func (r *Repository) CreateMany(
	data []WeeklyStorageItem,
) error {
	if len(data) == 0 {
		return nil
	}

	return r.db.Create(&data).Error
}

func (r *Repository) Replace(
	weeklyStorageID uuid.UUID,
	data []WeeklyStorageItem,
) error {
	storageIDs := make([]int, 0, len(data))

	for _, item := range data {
		storageIDs = append(storageIDs, item.StorageID)
	}

	query := r.db.Where(
		"weekly_storage_id = ?",
		weeklyStorageID,
	)

	if len(storageIDs) > 0 {
		query = query.Where("storage_id NOT IN ?", storageIDs)
	}

	if err := query.Delete(&WeeklyStorageItem{}).Error; err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return r.db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "weekly_storage_id"},
				{Name: "storage_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"total_gb",
				"used_gb",
				"available_gb",
				"remarks",
				"updated_at",
			}),
		}).
		Create(&data).Error
}
