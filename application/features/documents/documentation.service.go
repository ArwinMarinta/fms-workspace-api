package documents

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fms-workspace-api/application/helpers"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalidRequest = errors.New("invalid documentation request")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func validateRequest(request CreateRequest) error {
	if strings.TrimSpace(request.Title) == "" {
		return fmt.Errorf(
			"%w: title is required",
			ErrInvalidRequest,
		)
	}

	if request.CategoryID <= 0 {
		return fmt.Errorf(
			"%w: invalid category ID",
			ErrInvalidRequest,
		)
	}

	if request.SourceID != nil && *request.SourceID <= 0 {
		return fmt.Errorf(
			"%w: invalid source ID",
			ErrInvalidRequest,
		)
	}

	if !helpers.IsValidHTTPURL(request.DocumentURL) {
		return fmt.Errorf(
			"%w: document URL must use HTTP or HTTPS",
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

func normalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := make(map[string]bool)

	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		key := strings.ToLower(tag)

		if tag == "" || seen[key] {
			continue
		}

		seen[key] = true
		result = append(result, tag)
	}

	return result
}

func applyRequest(
	data *Documentation,
	request CreateRequest,
) {
	data.CategoryID = request.CategoryID
	data.SourceID = request.SourceID
	data.Title = strings.TrimSpace(request.Title)
	data.DocumentURL = strings.TrimSpace(request.DocumentURL)
	data.Description = strings.TrimSpace(request.Description)
	data.Tags = normalizeTags(request.Tags)
	data.IsFavorite = request.IsFavorite
	data.IsActive = *request.IsActive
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
) (*Documentation, error) {
	repository := NewRepository(s.db.WithContext(ctx))

	return repository.FindByID(id)
}

func (s *Service) Create(
	ctx context.Context,
	request CreateRequest,
	userID uuid.UUID,
) (*Documentation, error) {
	if err := validateRequest(request); err != nil {
		return nil, err
	}

	repository := NewRepository(s.db.WithContext(ctx))

	data := &Documentation{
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
) (*Documentation, error) {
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
) (*Documentation, error) {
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
