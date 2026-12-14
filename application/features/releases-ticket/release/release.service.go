package release

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fms-workspace-api/application/features/releases-ticket/custodian_request"
	"fms-workspace-api/application/features/releases-ticket/digitech_review"
	"fms-workspace-api/application/features/releases-ticket/release_item"
	"fms-workspace-api/application/features/releases-ticket/release_repository"
	"fms-workspace-api/application/features/releases-ticket/ticket"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidRequest        = errors.New("invalid release request")
	ErrDuplicateRepository   = errors.New("duplicate repository")
	ErrTicketIdentityChanged = errors.New("ticket code or source cannot be changed")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Validate request
func validateRequest(request ReleaseRequest) error {
	if strings.TrimSpace(request.Ticket.TicketCode) == "" {
		return fmt.Errorf(
			"%w: ticket_code is required",
			ErrInvalidRequest,
		)
	}

	if strings.TrimSpace(request.Ticket.Title) == "" {
		return fmt.Errorf(
			"%w: title is required",
			ErrInvalidRequest,
		)
	}

	repositoryIDs := make(map[int]bool)

	for _, repository := range request.Repositories {
		if repositoryIDs[repository.RepositoryID] {
			return fmt.Errorf(
				"%w: repository_id %d",
				ErrDuplicateRepository,
				repository.RepositoryID,
			)
		}

		repositoryIDs[repository.RepositoryID] = true
	}

	// ALL REPOSITORY tidak boleh dipilih bersamaan
	// dengan repository lainnya.
	if repositoryIDs[7] && len(repositoryIDs) > 1 {
		return fmt.Errorf(
			"%w: ALL REPOSITORY cannot be combined with other repositories",
			ErrInvalidRequest,
		)
	}

	return nil
}

// Build ticket model
func buildTicket(
	request TicketRequest,
) *ticket.Ticket {
	return &ticket.Ticket{
		TicketCode: strings.ToUpper(
			strings.TrimSpace(request.TicketCode),
		),
		Title:              strings.TrimSpace(request.Title),
		SourceID:           request.SourceID,
		SprintID:           request.SprintID,
		ModuleIDs:          request.ModuleIDs,
		DeveloperIDs:       request.DeveloperIDs,
		TicketLink:         strings.TrimSpace(request.TicketLink),
		FeatureDescription: request.FeatureDescription,
		Background:         request.Background,
	}
}

// Build release item model
func buildReleaseItem(
	request ReleaseItemRequest,
	ticketID uuid.UUID,
	userID uuid.UUID,
) *release_item.ReleaseItem {
	return &release_item.ReleaseItem{
		TicketID:        ticketID,
		ReleaseDate:     request.ReleaseDate,
		ReleaseTime:     request.ReleaseTime,
		ReleaseTypeIDs:  request.ReleaseTypeIDs,
		ReleasedByID:    request.ReleasedByID,
		QAStatusID:      request.QAStatusID,
		ReleaseStatusID: request.ReleaseStatusID,
		Impact:          request.Impact,
		Remarks:         request.Remarks,
		CreatedByID:     userID,
	}
}

// Build repositories
func buildRepositories(
	releaseItemID uuid.UUID,
	requests []ReleaseRepositoryRequest,
) []release_repository.ReleaseRepository {
	result := make(
		[]release_repository.ReleaseRepository,
		0,
		len(requests),
	)

	for _, request := range requests {
		tags := request.Tags
		mergeRequests := request.MergeRequests

		if tags == nil {
			tags = []string{}
		}

		if mergeRequests == nil {
			mergeRequests = []string{}
		}

		result = append(
			result,
			release_repository.ReleaseRepository{
				ReleaseItemID:   releaseItemID,
				RepositoryID:    request.RepositoryID,
				Tags:            tags,
				MergeRequests:   mergeRequests,
				ReleaseStatusID: request.ReleaseStatusID,
				Remarks:         request.Remarks,
			},
		)
	}

	return result
}

// Save Custodian Request
func (s *Service) saveCustodianRequest(
	tx *gorm.DB,
	ticketID uuid.UUID,
	request *CustodianRequestDTO,
) error {
	if request == nil {
		return nil
	}

	repository := custodian_request.NewRepository(tx)

	data := &custodian_request.CustodianRequest{
		TicketID:     ticketID,
		PriorityID:   request.PriorityID,
		RequestToID:  request.RequestToID,
		RequestViaID: request.RequestViaID,
	}

	return repository.Upsert(data)
}

// Save Digitech Review
func (s *Service) saveDigitechReview(
	tx *gorm.DB,
	ticketID uuid.UUID,
	request *DigitechReviewRequest,
) error {
	if request == nil {
		return nil
	}

	repository := digitech_review.NewRepository(tx)

	data := &digitech_review.DigitechReview{
		TicketID:       ticketID,
		ReviewDate:     request.ReviewDate,
		ReviewerID:     request.ReviewerID,
		ReviewStatusID: request.ReviewStatusID,
		Feedback:       request.Feedback,
	}

	if request.ID != "" {
		id, err := uuid.Parse(request.ID)

		if err != nil || id == uuid.Nil {
			return ErrInvalidRequest
		}

		data.ID = id

		return repository.Update(data)
	}

	return repository.Create(data)
}

// Build Detail Response
func (s *Service) getDetail(
	db *gorm.DB,
	id uuid.UUID,
) (*ReleaseDetailResponse, error) {
	itemRepository := release_item.NewRepository(db)

	item, err := itemRepository.FindByID(id)

	if err != nil {
		return nil, err
	}

	custodianRepository := custodian_request.NewRepository(db)

	custodian, err := custodianRepository.
		FindByTicketID(item.TicketID)

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		custodian = nil
	}

	reviewRepository := digitech_review.NewRepository(db)

	reviews, err := reviewRepository.
		FindByTicketID(item.TicketID)

	if err != nil {
		return nil, err
	}

	repositoryRepo := release_repository.NewRepository(db)

	repositories, err := repositoryRepo.
		FindByReleaseItemID(item.ID)

	if err != nil {
		return nil, err
	}

	return &ReleaseDetailResponse{
		ReleaseItem:      *item,
		CustodianRequest: custodian,
		DigitechReviews:  reviews,
		Repositories:     repositories,
	}, nil
}

// GET ALL RELEASES
func (s *Service) FindAll(
	ctx context.Context,
	request ReleaseQuery,
) (*ReleaseListResponse, error) {
	db := s.db.WithContext(ctx)

	if request.Page <= 0 {
		request.Page = 1
	}

	if request.Limit <= 0 {
		request.Limit = 10
	}

	if request.Limit > 100 {
		request.Limit = 100
	}

	if request.StartDate != "" &&
		request.EndDate != "" &&
		request.StartDate > request.EndDate {
		return nil, fmt.Errorf(
			"%w: start_date cannot exceed end_date",
			ErrInvalidRequest,
		)
	}

	itemRepository := release_item.NewRepository(db)

	items, total, err := itemRepository.FindAll(
		release_item.Filter{
			Search:          request.Search,
			SourceID:        request.SourceID,
			SprintID:        request.SprintID,
			ReleaseStatusID: request.ReleaseStatusID,
			DeveloperID:     request.DeveloperID,
			StartDate:       request.StartDate,
			EndDate:         request.EndDate,
			Page:            request.Page,
			Limit:           request.Limit,
		},
	)

	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(items))

	for _, item := range items {
		ids = append(ids, item.ID)
	}

	repositoryRepo := release_repository.NewRepository(db)

	repositories, err := repositoryRepo.
		FindByReleaseItemIDs(ids)

	if err != nil {
		return nil, err
	}

	repositoryMap := make(
		map[uuid.UUID][]release_repository.ReleaseRepository,
	)

	for _, repository := range repositories {
		repositoryMap[repository.ReleaseItemID] = append(
			repositoryMap[repository.ReleaseItemID],
			repository,
		)
	}

	result := make(
		[]ReleaseListItemResponse,
		0,
		len(items),
	)

	for _, item := range items {
		data := repositoryMap[item.ID]

		if data == nil {
			data = []release_repository.ReleaseRepository{}
		}

		result = append(
			result,
			ReleaseListItemResponse{
				ReleaseItem:  item,
				Repositories: data,
			},
		)
	}

	totalPages := (total + int64(request.Limit) - 1) /
		int64(request.Limit)

	return &ReleaseListResponse{
		Items: result,
		Pagination: Pagination{
			Page:       request.Page,
			Limit:      request.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GET RELEASE DETAIL
func (s *Service) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*ReleaseDetailResponse, error) {
	return s.getDetail(
		s.db.WithContext(ctx),
		id,
	)
}

// CREATE SINGLE OR MULTIPLE RELEASE
func (s *Service) Create(
	ctx context.Context,
	request CreateReleaseRequest,
	userID uuid.UUID,
) ([]ReleaseDetailResponse, error) {
	result := make(
		[]ReleaseDetailResponse,
		0,
		len(request.Items),
	)

	err := s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			ticketRepository := ticket.NewRepository(tx)
			itemRepository := release_item.NewRepository(tx)
			repositoryRepo := release_repository.NewRepository(tx)

			for index, item := range request.Items {
				if err := validateRequest(item); err != nil {
					return fmt.Errorf(
						"item %d: %w",
						index+1,
						err,
					)
				}

				ticketData := buildTicket(item.Ticket)

				existingTicket, err := ticketRepository.
					FindByCode(
						ticketData.TicketCode,
						ticketData.SourceID,
					)

				switch {
				case errors.Is(err, gorm.ErrRecordNotFound):
					if err := ticketRepository.Create(
						ticketData,
					); err != nil {
						return err
					}

				case err != nil:
					return err

				default:
					// Ticket existing digunakan kembali
					// tanpa mengubah metadata tiket.
					ticketData = existingTicket
				}

				if err := s.saveCustodianRequest(
					tx,
					ticketData.ID,
					item.CustodianRequest,
				); err != nil {
					return err
				}

				if err := s.saveDigitechReview(
					tx,
					ticketData.ID,
					item.DigitechReview,
				); err != nil {
					return err
				}

				releaseData := buildReleaseItem(
					item.ReleaseItem,
					ticketData.ID,
					userID,
				)

				if err := itemRepository.Create(
					releaseData,
				); err != nil {
					return err
				}

				repositories := buildRepositories(
					releaseData.ID,
					item.Repositories,
				)

				if err := repositoryRepo.CreateMany(
					repositories,
				); err != nil {
					return err
				}

				detail, err := s.getDetail(
					tx,
					releaseData.ID,
				)

				if err != nil {
					return err
				}

				result = append(result, *detail)
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// UPDATE RELEASE
func (s *Service) Update(
	ctx context.Context,
	id uuid.UUID,
	request UpdateReleaseRequest,
) (*ReleaseDetailResponse, error) {
	if err := validateRequest(request); err != nil {
		return nil, err
	}

	var result *ReleaseDetailResponse

	err := s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			itemRepository := release_item.NewRepository(tx)
			ticketRepository := ticket.NewRepository(tx)
			repositoryRepo := release_repository.NewRepository(tx)

			existingItem, err := itemRepository.FindByID(id)

			if err != nil {
				return err
			}

			existingTicket, err := ticketRepository.
				FindByID(existingItem.TicketID)

			if err != nil {
				return err
			}

			ticketData := buildTicket(request.Ticket)

			if ticketData.TicketCode != existingTicket.TicketCode ||
				ticketData.SourceID != existingTicket.SourceID {
				return ErrTicketIdentityChanged
			}

			ticketData.ID = existingTicket.ID

			if err := ticketRepository.Update(
				ticketData,
			); err != nil {
				return err
			}

			releaseData := buildReleaseItem(
				request.ReleaseItem,
				existingItem.TicketID,
				existingItem.CreatedByID,
			)

			releaseData.ID = existingItem.ID

			if err := itemRepository.Update(
				releaseData,
			); err != nil {
				return err
			}

			if err := s.saveCustodianRequest(
				tx,
				existingItem.TicketID,
				request.CustodianRequest,
			); err != nil {
				return err
			}

			if err := s.saveDigitechReview(
				tx,
				existingItem.TicketID,
				request.DigitechReview,
			); err != nil {
				return err
			}

			repositories := buildRepositories(
				existingItem.ID,
				request.Repositories,
			)

			if err := repositoryRepo.Replace(
				existingItem.ID,
				repositories,
			); err != nil {
				return err
			}

			result, err = s.getDetail(
				tx,
				existingItem.ID,
			)

			return err
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// DELETE RELEASE
func (s *Service) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	repository := release_item.NewRepository(
		s.db.WithContext(ctx),
	)

	return repository.Delete(id)
}
