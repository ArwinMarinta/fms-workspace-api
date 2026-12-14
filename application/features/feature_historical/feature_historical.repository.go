package feature_historical

import (
	"context"
	"errors"

	"fms-workspace-api/application/features/feature_historical_revision"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrVersionConflict = errors.New(
	"documentation version conflict",
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(
	db *gorm.DB,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(
	ctx context.Context,
	request FindAllRequest,
) ([]FeatureHistorical, error) {
	data := make([]FeatureHistorical, 0)

	query := r.db.WithContext(ctx).
		Model(&FeatureHistorical{})

	if request.Search != "" {
		query = query.Where(
			"name ILIKE ?",
			"%"+request.Search+"%",
		)
	}

	if request.SourceID != 0 {
		query = query.Where(
			"source_id = ?",
			request.SourceID,
		)
	}

	if request.ModuleID != 0 {
		query = query.Where(
			"module_id = ?",
			request.ModuleID,
		)
	}

	if request.IsActive != nil {
		query = query.Where(
			"is_active = ?",
			*request.IsActive,
		)
	}

	err := query.
		Order("updated_at DESC").
		Find(&data).
		Error

	return data, err
}

func (r *Repository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*FeatureHistorical, error) {
	var data FeatureHistorical

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&data).
		Error

	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (r *Repository) Create(
	ctx context.Context,
	feature *FeatureHistorical,
	revision *feature_historical_revision.FeatureHistoricalRevision,
) error {
	return r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			if err := tx.Create(feature).Error; err != nil {
				return err
			}

			revision.FeatureHistoricalID = feature.ID
			revision.Version = 1

			if err := tx.Create(revision).Error; err != nil {
				return err
			}

			return nil
		},
	)
}

func (r *Repository) Update(
	ctx context.Context,
	id uuid.UUID,
	updates map[string]interface{},
) (*FeatureHistorical, error) {
	var feature FeatureHistorical

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			if err := tx.
				Clauses(clause.Locking{
					Strength: "UPDATE",
				}).
				Where("id = ?", id).
				First(&feature).
				Error; err != nil {
				return err
			}

			if err := tx.
				Model(&feature).
				Updates(updates).
				Error; err != nil {
				return err
			}

			return tx.
				Where("id = ?", id).
				First(&feature).
				Error
		},
	)

	if err != nil {
		return nil, err
	}

	return &feature, nil
}

func (r *Repository) FindRevisions(
	ctx context.Context,
	featureID uuid.UUID,
) ([]feature_historical_revision.FeatureHistoricalRevision, error) {
	data := make(
		[]feature_historical_revision.FeatureHistoricalRevision,
		0,
	)

	err := r.db.WithContext(ctx).
		Where(
			"feature_historical_id = ?",
			featureID,
		).
		Order("version DESC").
		Find(&data).
		Error

	return data, err
}

func (r *Repository) FindRevisionByVersion(
	ctx context.Context,
	featureID uuid.UUID,
	version uint,
) (*feature_historical_revision.FeatureHistoricalRevision, error) {
	var data feature_historical_revision.FeatureHistoricalRevision

	err := r.db.WithContext(ctx).
		Where(
			"feature_historical_id = ? AND version = ?",
			featureID,
			version,
		).
		First(&data).
		Error

	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (r *Repository) CreateRevision(
	ctx context.Context,
	featureID uuid.UUID,
	baseVersion uint,
	revision *feature_historical_revision.FeatureHistoricalRevision,
) error {
	return r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			var feature FeatureHistorical

			// Lock parent feature.
			if err := tx.
				Clauses(clause.Locking{
					Strength: "UPDATE",
				}).
				Where("id = ?", featureID).
				First(&feature).
				Error; err != nil {
				return err
			}

			// Validate current version.
			if feature.CurrentVersion != baseVersion {
				return ErrVersionConflict
			}

			nextVersion := feature.CurrentVersion + 1

			revision.FeatureHistoricalID = feature.ID
			revision.Version = nextVersion

			// Insert new revision.
			if err := tx.Create(revision).Error; err != nil {
				return err
			}

			// Update current version.
			if err := tx.
				Model(&feature).
				Updates(map[string]interface{}{
					"current_version": nextVersion,
					"updated_by":      revision.CreatedBy,
				}).
				Error; err != nil {
				return err
			}

			return nil
		},
	)
}