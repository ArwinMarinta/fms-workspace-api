package quick_access

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fms-workspace-api/application/helpers"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalidRequest = errors.New("invalid quick access request")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func validateRequest(request CreateRequest) error {
	if strings.TrimSpace(request.Name) == "" {
		return fmt.Errorf(
			"%w: name is required",
			ErrInvalidRequest,
		)
	}

	if request.CategoryID <= 0 {
		return fmt.Errorf(
			"%w: invalid category ID",
			ErrInvalidRequest,
		)
	}

	if !helpers.IsValidHTTPURL(request.URL) {
		return fmt.Errorf(
			"%w: URL must use HTTP or HTTPS",
			ErrInvalidRequest,
		)
	}

	if request.SortOrder < 0 {
		return fmt.Errorf(
			"%w: invalid sort order",
			ErrInvalidRequest,
		)
	}

	if request.IsActive == nil {
		return fmt.Errorf(
			"%w: is_active is required",
			ErrInvalidRequest,
		)
	}

	return nil
}

func applyRequest(
	data *QuickAccessTool,
	request CreateRequest,
) {
	data.CategoryID = request.CategoryID
	data.Name = strings.TrimSpace(request.Name)
	data.URL = strings.TrimSpace(request.URL)
	data.Description = strings.TrimSpace(request.Description)
	data.Icon = strings.TrimSpace(request.Icon)
	data.SortOrder = request.SortOrder
	data.IsFavorite = request.IsFavorite
	data.IsActive = *request.IsActive

	if data.Icon == "" {
		data.Icon = "external-link"
	}
}

func (s *Service) FindAll(
	ctx context.Context,
	request Query,
) (*ListResponse, error) {
	request.Page, request.Limit = helpers.NormalizePagination(
		request.Page,
		request.Limit,
	)

	repository := NewRepository(s.db.WithContext(ctx))

	items, total, err := repository.FindAll(request)

	if err != nil {
		return nil, err
	}

	return &ListResponse{
		Items: items,
		Pagination: Pagination{
			Page:       request.Page,
			Limit:      request.Limit,
			Total:      total,
			TotalPages: (total + int64(request.Limit) - 1) / int64(request.Limit),
		},
	}, nil
}

func (s *Service) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*QuickAccessTool, error) {
	repository := NewRepository(s.db.WithContext(ctx))

	return repository.FindByID(id)
}

func (s *Service) Create(
	ctx context.Context,
	request CreateRequest,
	userID uuid.UUID,
) (*QuickAccessTool, error) {
	if err := validateRequest(request); err != nil {
		return nil, err
	}

	repository := NewRepository(s.db.WithContext(ctx))

	data := &QuickAccessTool{
		CreatedByID: userID,
	}

	applyRequest(data, request)

	if err := repository.Create(data); err != nil {
		return nil, err
	}

	return data, nil
}

func (s *Service) Update(
	ctx context.Context,
	id uuid.UUID,
	request UpdateRequest,
) (*QuickAccessTool, error) {
	if err := validateRequest(request); err != nil {
		return nil, err
	}

	repository := NewRepository(s.db.WithContext(ctx))

	data, err := repository.FindByID(id)

	if err != nil {
		return nil, err
	}

	applyRequest(data, request)

	if err := repository.Update(data); err != nil {
		return nil, err
	}

	return repository.FindByID(id)
}

func (s *Service) UpdateFavorite(
	ctx context.Context,
	id uuid.UUID,
	request FavoriteRequest,
) (*QuickAccessTool, error) {
	if request.IsFavorite == nil {
		return nil, ErrInvalidRequest
	}

	repository := NewRepository(s.db.WithContext(ctx))

	if err := repository.UpdateFavorite(
		id,
		*request.IsFavorite,
	); err != nil {
		return nil, err
	}

	return repository.FindByID(id)
}

func (s *Service) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	repository := NewRepository(s.db.WithContext(ctx))

	return repository.Delete(id)
}
