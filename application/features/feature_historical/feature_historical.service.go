package feature_historical

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fms-workspace-api/application/features/feature_historical_revision"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalidInput = errors.New(
	"invalid input",
)

type Service struct {
	repository *Repository
}

func NewService(
	db *gorm.DB,
) *Service {
	return &Service{
		repository: NewRepository(db),
	}
}

func (s *Service) FindAll(
	ctx context.Context,
	request FindAllRequest,
) ([]FeatureHistorical, error) {
	return s.repository.FindAll(
		ctx,
		request,
	)
}

func (s *Service) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*FeatureHistoricalDetailResponse, error) {
	feature, err := s.repository.FindByID(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	revision, err := s.repository.FindRevisionByVersion(
		ctx,
		feature.ID,
		feature.CurrentVersion,
	)

	if err != nil {
		return nil, err
	}

	return &FeatureHistoricalDetailResponse{
		FeatureHistorical: *feature,
		CurrentRevision:   *revision,
	}, nil
}

func (s *Service) Create(
	ctx context.Context,
	request CreateFeatureHistoricalRequest,
	userID uuid.UUID,
) (*FeatureHistoricalDetailResponse, error) {
	if request.SourceID == 0 {
		return nil, fmt.Errorf(
			"%w: source_id is required",
			ErrInvalidInput,
		)
	}

	if request.ModuleID == 0 {
		return nil, fmt.Errorf(
			"%w: module_id is required",
			ErrInvalidInput,
		)
	}

	name := strings.TrimSpace(request.Name)

	if name == "" {
		return nil, fmt.Errorf(
			"%w: name is required",
			ErrInvalidInput,
		)
	}

	revision, err := buildRevision(
		request.RevisionRequest,
		userID,
		false,
	)

	if err != nil {
		return nil, err
	}

	feature := &FeatureHistorical{
		SourceID:       request.SourceID,
		ModuleID:       request.ModuleID,
		Name:           name,
		CurrentVersion: 1,
		IsActive:       true,
		CreatedBy:      userID,
		UpdatedBy:      userID,
	}

	err = s.repository.Create(
		ctx,
		feature,
		revision,
	)

	if err != nil {
		return nil, err
	}

	return &FeatureHistoricalDetailResponse{
		FeatureHistorical: *feature,
		CurrentRevision:   *revision,
	}, nil
}

func (s *Service) Update(
	ctx context.Context,
	id uuid.UUID,
	request UpdateFeatureHistoricalRequest,
	userID uuid.UUID,
) (*FeatureHistorical, error) {
	updates := make(map[string]interface{})

	if request.SourceID != nil {
		if *request.SourceID == 0 {
			return nil, fmt.Errorf(
				"%w: source_id must be greater than 0",
				ErrInvalidInput,
			)
		}

		updates["source_id"] = *request.SourceID
	}

	if request.ModuleID != nil {
		if *request.ModuleID == 0 {
			return nil, fmt.Errorf(
				"%w: module_id must be greater than 0",
				ErrInvalidInput,
			)
		}

		updates["module_id"] = *request.ModuleID
	}

	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)

		if name == "" {
			return nil, fmt.Errorf(
				"%w: name cannot be empty",
				ErrInvalidInput,
			)
		}

		updates["name"] = name
	}

	if request.IsActive != nil {
		updates["is_active"] = *request.IsActive
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf(
			"%w: no fields to update",
			ErrInvalidInput,
		)
	}

	updates["updated_by"] = userID

	return s.repository.Update(
		ctx,
		id,
		updates,
	)
}

func (s *Service) FindRevisions(
	ctx context.Context,
	featureID uuid.UUID,
) ([]feature_historical_revision.FeatureHistoricalRevision, error) {
	_, err := s.repository.FindByID(
		ctx,
		featureID,
	)

	if err != nil {
		return nil, err
	}

	return s.repository.FindRevisions(
		ctx,
		featureID,
	)
}

func (s *Service) FindRevisionByVersion(
	ctx context.Context,
	featureID uuid.UUID,
	version uint,
) (*feature_historical_revision.FeatureHistoricalRevision, error) {
	return s.repository.FindRevisionByVersion(
		ctx,
		featureID,
		version,
	)
}

func (s *Service) CreateRevision(
	ctx context.Context,
	featureID uuid.UUID,
	request CreateRevisionRequest,
	userID uuid.UUID,
) (*feature_historical_revision.FeatureHistoricalRevision, error) {
	revision, err := buildRevision(
		request.RevisionRequest,
		userID,
		true,
	)

	if err != nil {
		return nil, err
	}

	err = s.repository.CreateRevision(
		ctx,
		featureID,
		request.BaseVersion,
		revision,
	)

	if err != nil {
		return nil, err
	}

	return revision, nil
}

func buildRevision(
	request RevisionRequest,
	userID uuid.UUID,
	isUpdate bool,
) (*feature_historical_revision.FeatureHistoricalRevision, error) {
	if request.RequesterTypeID == 0 {
		return nil, fmt.Errorf(
			"%w: requester_type_id is required",
			ErrInvalidInput,
		)
	}

	title := strings.TrimSpace(request.Title)

	if title == "" {
		return nil, fmt.Errorf(
			"%w: title is required",
			ErrInvalidInput,
		)
	}

	if strings.TrimSpace(request.Description) == "" {
		return nil, fmt.Errorf(
			"%w: description is required",
			ErrInvalidInput,
		)
	}

	changeSummary := strings.TrimSpace(
		request.ChangeSummary,
	)

	reason := strings.TrimSpace(
		request.Reason,
	)

	if isUpdate && changeSummary == "" {
		return nil, fmt.Errorf(
			"%w: change_summary is required",
			ErrInvalidInput,
		)
	}

	if isUpdate && reason == "" {
		return nil, fmt.Errorf(
			"%w: reason is required",
			ErrInvalidInput,
		)
	}

	if !isUpdate && changeSummary == "" {
		changeSummary = "Initial documentation"
	}

	if request.TicketID != nil &&
		*request.TicketID == uuid.Nil {

		return nil, fmt.Errorf(
			"%w: invalid ticket_id",
			ErrInvalidInput,
		)
	}

	var requestDate *time.Time

	if request.RequestDate != nil {
		parsedDate, err := time.Parse(
			"2006-01-02",
			*request.RequestDate,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"%w: request_date must use YYYY-MM-DD format",
				ErrInvalidInput,
			)
		}

		requestDate = &parsedDate
	}

	return &feature_historical_revision.FeatureHistoricalRevision{
		Title:           title,
		Description:     request.Description,
		ChangeSummary:   changeSummary,
		Reason:          reason,
		RequesterTypeID: request.RequesterTypeID,
		RequesterName:   strings.TrimSpace(request.RequesterName),
		RequestDate:     requestDate,
		TicketID:        request.TicketID,
		ReferenceURL:    request.ReferenceURL,
		CreatedBy:       userID,
	}, nil
}