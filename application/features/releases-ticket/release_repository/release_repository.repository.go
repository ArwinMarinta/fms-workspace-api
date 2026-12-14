package release_repository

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

func (r *Repository) FindByReleaseItemID(
	releaseItemID uuid.UUID,
) ([]ReleaseRepository, error) {
	data := make([]ReleaseRepository, 0)

	err := r.db.
		Where("release_item_id = ?", releaseItemID).
		Order("repository_id ASC").
		Find(&data).Error

	return data, err
}

func (r *Repository) FindByReleaseItemIDs(
	ids []uuid.UUID,
) ([]ReleaseRepository, error) {
	data := make([]ReleaseRepository, 0)

	if len(ids) == 0 {
		return data, nil
	}

	err := r.db.
		Where("release_item_id IN ?", ids).
		Order("repository_id ASC").
		Find(&data).Error

	return data, err
}

func (r *Repository) CreateMany(
	data []ReleaseRepository,
) error {
	if len(data) == 0 {
		return nil
	}

	return r.db.
		Omit("ReleaseItem").
		Create(&data).Error
}

func (r *Repository) Replace(
	releaseItemID uuid.UUID,
	data []ReleaseRepository,
) error {
	repositoryIDs := make([]int, 0, len(data))

	for _, item := range data {
		repositoryIDs = append(
			repositoryIDs,
			item.RepositoryID,
		)
	}

	query := r.db.Where(
		"release_item_id = ?",
		releaseItemID,
	)

	if len(repositoryIDs) > 0 {
		query = query.Where(
			"repository_id NOT IN ?",
			repositoryIDs,
		)
	}

	if err := query.Delete(
		&ReleaseRepository{},
	).Error; err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return r.db.
		Omit("ReleaseItem").
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "release_item_id"},
				{Name: "repository_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"tags",
				"merge_requests",
				"release_status_id",
				"remarks",
				"updated_at",
			}),
		}).
		Create(&data).Error
}
