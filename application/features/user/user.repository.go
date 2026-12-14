package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	user *User,
) error {
	return r.db.
		WithContext(ctx).
		Create(user).
		Error
}

func (r *Repository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*User, error) {
	var user User

	err := r.db.
		WithContext(ctx).
		Where("id = ?", id).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	var user User

	err := r.db.
		WithContext(ctx).
		Where("email = ?", email).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) FindByUsername(
	ctx context.Context,
	username string,
) (*User, error) {
	var user User

	err := r.db.
		WithContext(ctx).
		Where("username = ?", username).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) FindByIdentifier(
	ctx context.Context,
	identifier string,
) (*User, error) {
	var user User

	err := r.db.
		WithContext(ctx).
		Where(
			"email = ? OR username = ?",
			identifier,
			identifier,
		).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) UpdateLastLogin(
	ctx context.Context,
	id uuid.UUID,
) error {
	return r.db.
		WithContext(ctx).
		Model(&User{}).
		Where("id = ?", id).
		Update("last_login_at", time.Now().UTC()).
		Error
}
