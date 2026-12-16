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
	"gorm.io/gorm/clause"
)

// ==========================================
// ERRORS
// ==========================================

var (
	ErrInvalidRequest        = errors.New("invalid release request")
	ErrDuplicateRepository   = errors.New("duplicate repository")
	ErrTicketIdentityChanged = errors.New("ticket code or source cannot be changed")
)

// ==========================================
// SERVICE
// ==========================================

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

// ==========================================
// VALIDATE REQUEST
// ==========================================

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

	// ALL REPOSITORY cannot be combined
	// with other repositories.
	if repositoryIDs[7] && len(repositoryIDs) > 1 {
		return fmt.Errorf(
			"%w: ALL REPOSITORY cannot be combined with other repositories",
			ErrInvalidRequest,
		)
	}

	return nil
}

// ==========================================
// LOCK TICKET
// ==========================================

// Prevent concurrent requests from creating
// identical reviews for the same ticket.
func lockTicket(
	tx *gorm.DB,
	ticketID uuid.UUID,
) error {
	var existingTicket ticket.Ticket

	return tx.
		Clauses(
			clause.Locking{
				Strength: "UPDATE",
			},
		).
		Where("id = ?", ticketID).
		First(&existingTicket).
		Error
}

// ==========================================
// BUILD TICKET MODEL
// ==========================================

func buildTicket(
	request TicketRequest,
) *ticket.Ticket {
	return &ticket.Ticket{
		TicketCode: strings.ToUpper(
			strings.TrimSpace(request.TicketCode),
		),

		Title: strings.TrimSpace(
			request.Title,
		),

		SourceID:           request.SourceID,
		SprintID:           request.SprintID,
		ModuleIDs:          request.ModuleIDs,
		DeveloperIDs:       request.DeveloperIDs,
		TicketLink:         strings.TrimSpace(request.TicketLink),
		FeatureDescription: request.FeatureDescription,
		Background:         request.Background,
	}
}

// ==========================================
// BUILD RELEASE ITEM MODEL
// ==========================================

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

// ==========================================
// BUILD RELEASE REPOSITORIES
// ==========================================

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

// ==========================================
// SAVE CUSTODIAN REQUEST
// ==========================================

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

// ==========================================
// SAVE DIGITECH REVIEWS
// ==========================================

func (s *Service) saveDigitechReviews(
	tx *gorm.DB,
	ticketID uuid.UUID,
	requests []DigitechReviewRequest,
) error {
	if len(requests) == 0 {
		return nil
	}

	repository := digitech_review.NewRepository(tx)

	for index, request := range requests {

		// ======================================
		// BUILD DIGITECH REVIEW
		// ======================================

		data := &digitech_review.DigitechReview{
			TicketID:       ticketID,
			ReviewDate:     request.ReviewDate,
			ReviewerID:     request.ReviewerID,
			ReviewStatusID: request.ReviewStatusID,
			Feedback:       strings.TrimSpace(request.Feedback),
		}

		// ======================================
		// UPDATE EXISTING DIGITECH REVIEW
		// ======================================

		if request.ID != "" {
			reviewID, err := uuid.Parse(request.ID)

			if err != nil || reviewID == uuid.Nil {
				return fmt.Errorf(
					"%w: invalid digitech review ID at item %d",
					ErrInvalidRequest,
					index+1,
				)
			}

			var existingReview digitech_review.DigitechReview

			err = tx.
				Where(
					"id = ? AND ticket_id = ?",
					reviewID,
					ticketID,
				).
				First(&existingReview).
				Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf(
					"%w: digitech review does not belong to this ticket",
					ErrInvalidRequest,
				)
			}

			if err != nil {
				return err
			}

			// Check duplicate against other reviews.
			var duplicateCount int64

			if err := tx.
				Model(&digitech_review.DigitechReview{}).
				Where(
					`ticket_id = ?
					AND id <> ?
					AND review_date IS NOT DISTINCT FROM CAST(? AS date)
					AND reviewer_id IS NOT DISTINCT FROM ?
					AND review_status_id IS NOT DISTINCT FROM ?
					AND TRIM(COALESCE(feedback, '')) = ?`,
					ticketID,
					reviewID,
					data.ReviewDate,
					data.ReviewerID,
					data.ReviewStatusID,
					data.Feedback,
				).
				Count(&duplicateCount).
				Error; err != nil {
				return err
			}

			if duplicateCount > 0 {
				return fmt.Errorf(
					"%w: identical digitech review already exists",
					ErrInvalidRequest,
				)
			}

			if err := tx.
				Model(&existingReview).
				Updates(map[string]interface{}{
					"review_date":      data.ReviewDate,
					"reviewer_id":      data.ReviewerID,
					"review_status_id": data.ReviewStatusID,
					"feedback":         data.Feedback,
				}).
				Error; err != nil {
				return err
			}

			continue
		}

		// ======================================
		// CHECK IDENTICAL REVIEW
		// ======================================

		var existingReview digitech_review.DigitechReview

		err := tx.
			Where(
				`ticket_id = ?
				AND review_date IS NOT DISTINCT FROM CAST(? AS date)
				AND reviewer_id IS NOT DISTINCT FROM ?
				AND review_status_id IS NOT DISTINCT FROM ?
				AND TRIM(COALESCE(feedback, '')) = ?`,
				ticketID,
				data.ReviewDate,
				data.ReviewerID,
				data.ReviewStatusID,
				data.Feedback,
			).
			First(&existingReview).
			Error

		switch {
		case err == nil:
			// Skip if identical review already exists.
			continue

		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}

		// ======================================
		// CREATE NEW REVIEW
		// ======================================

		if err := repository.Create(data); err != nil {
			return fmt.Errorf(
				"failed to create digitech review %d: %w",
				index+1,
				err,
			)
		}
	}

	return nil
}

// ==========================================
// GET RELEASE DETAIL
// ==========================================

func (s *Service) getDetail(
	db *gorm.DB,
	id uuid.UUID,
) (*ReleaseDetailResponse, error) {

	// ======================================
	// GET RELEASE ITEM
	// ======================================

	itemRepository := release_item.NewRepository(db)

	item, err := itemRepository.FindByID(id)

	if err != nil {
		return nil, err
	}

	// ======================================
	// GET CUSTODIAN REQUEST
	// ======================================

	custodianRepository := custodian_request.NewRepository(db)

	custodian, err := custodianRepository.
		FindByTicketID(item.TicketID)

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		custodian = nil
	}

	// ======================================
	// GET DIGITECH REVIEWS
	// ======================================

	var reviews []digitech_review.DigitechReview

	if err := db.
		Where("ticket_id = ?", item.TicketID).
		Order("review_date ASC").
		Order("created_at ASC").
		Find(&reviews).
		Error; err != nil {
		return nil, err
	}

	if reviews == nil {
		reviews = []digitech_review.DigitechReview{}
	}

	// ======================================
	// GET RELEASE REPOSITORIES
	// ======================================

	repositoryRepo := release_repository.NewRepository(db)

	repositories, err := repositoryRepo.
		FindByReleaseItemID(item.ID)

	if err != nil {
		return nil, err
	}

	if repositories == nil {
		repositories = []release_repository.ReleaseRepository{}
	}

	// ======================================
	// BUILD RESPONSE
	// ======================================

	return &ReleaseDetailResponse{
		ReleaseItem:      *item,
		CustodianRequest: custodian,
		DigitechReviews:  reviews,
		Repositories:     repositories,
	}, nil
}

// ==========================================
// FIND ALL RELEASES
// ==========================================

func (s *Service) FindAll(
	ctx context.Context,
	request ReleaseQuery,
) (*ReleaseListResponse, error) {
	db := s.db.WithContext(ctx)

	// ======================================
	// VALIDATE PAGINATION
	// ======================================

	if request.Page <= 0 {
		request.Page = 1
	}

	if request.Limit <= 0 {
		request.Limit = 10
	}

	if request.Limit > 100 {
		request.Limit = 100
	}

	// ======================================
	// VALIDATE DATE RANGE
	// ======================================

	if request.StartDate != "" &&
		request.EndDate != "" &&
		request.StartDate > request.EndDate {
		return nil, fmt.Errorf(
			"%w: start_date cannot exceed end_date",
			ErrInvalidRequest,
		)
	}

	// ======================================
	// GET RELEASE ITEMS
	// ======================================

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

	totalPages := (total + int64(request.Limit) - 1) /
		int64(request.Limit)

	result := make(
		[]ReleaseListItemResponse,
		0,
		len(items),
	)

	pagination := Pagination{
		Page:       request.Page,
		Limit:      request.Limit,
		Total:      total,
		TotalPages: totalPages,
	}

	// Skip relation queries when no data.
	if len(items) == 0 {
		return &ReleaseListResponse{
			Items:      result,
			Pagination: pagination,
		}, nil
	}

	// ======================================
	// COLLECT RELEASE AND TICKET IDS
	// ======================================

	releaseIDs := make(
		[]uuid.UUID,
		0,
		len(items),
	)

	ticketIDs := make(
		[]uuid.UUID,
		0,
		len(items),
	)

	ticketIDMap := make(map[uuid.UUID]bool)

	for _, item := range items {
		releaseIDs = append(
			releaseIDs,
			item.ID,
		)

		if !ticketIDMap[item.TicketID] {
			ticketIDs = append(
				ticketIDs,
				item.TicketID,
			)

			ticketIDMap[item.TicketID] = true
		}
	}

	// ======================================
	// GET RELEASE REPOSITORIES
	// ======================================

	repositoryRepo := release_repository.NewRepository(db)

	repositories, err := repositoryRepo.
		FindByReleaseItemIDs(releaseIDs)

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

	// ======================================
	// GET CUSTODIAN REQUESTS
	// ======================================

	var custodianRequests []custodian_request.CustodianRequest

	if err := db.
		Where("ticket_id IN ?", ticketIDs).
		Order("created_at DESC").
		Find(&custodianRequests).
		Error; err != nil {
		return nil, err
	}

	custodianMap := make(
		map[uuid.UUID]*custodian_request.CustodianRequest,
	)

	for index := range custodianRequests {
		custodian := &custodianRequests[index]

		if _, exists := custodianMap[custodian.TicketID]; !exists {
			custodianMap[custodian.TicketID] = custodian
		}
	}

	// ======================================
	// GET DIGITECH REVIEWS
	// ======================================

	var digitechReviews []digitech_review.DigitechReview

	if err := db.
		Where("ticket_id IN ?", ticketIDs).
		Order("review_date ASC").
		Order("created_at ASC").
		Find(&digitechReviews).
		Error; err != nil {
		return nil, err
	}

	digitechReviewMap := make(
		map[uuid.UUID][]digitech_review.DigitechReview,
	)

	for _, review := range digitechReviews {
		digitechReviewMap[review.TicketID] = append(
			digitechReviewMap[review.TicketID],
			review,
		)
	}

	// ======================================
	// BUILD RELEASE LIST RESPONSE
	// ======================================

	for _, item := range items {
		itemRepositories := repositoryMap[item.ID]

		if itemRepositories == nil {
			itemRepositories = []release_repository.ReleaseRepository{}
		}

		itemReviews := digitechReviewMap[item.TicketID]

		if itemReviews == nil {
			itemReviews = []digitech_review.DigitechReview{}
		}

		result = append(
			result,
			ReleaseListItemResponse{
				ReleaseItem:      item,
				CustodianRequest: custodianMap[item.TicketID],
				DigitechReviews:  itemReviews,
				Repositories:     itemRepositories,
			},
		)
	}

	return &ReleaseListResponse{
		Items:      result,
		Pagination: pagination,
	}, nil
}

// ==========================================
// FIND BY ID
// ==========================================

func (s *Service) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*ReleaseDetailResponse, error) {
	return s.getDetail(
		s.db.WithContext(ctx),
		id,
	)
}

// ==========================================
// CREATE RELEASE
// ==========================================

func (s *Service) Create(
	ctx context.Context,
	request CreateReleaseRequest,
	userID uuid.UUID,
) ([]ReleaseDetailResponse, error) {
	if len(request.Items) == 0 {
		return nil, fmt.Errorf(
			"%w: release items are required",
			ErrInvalidRequest,
		)
	}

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

				// ==================================
				// VALIDATE REQUEST
				// ==================================

				if err := validateRequest(item); err != nil {
					return fmt.Errorf(
						"item %d: %w",
						index+1,
						err,
					)
				}

				// ==================================
				// BUILD TICKET
				// ==================================

				ticketData := buildTicket(item.Ticket)

				// ==================================
				// FIND OR CREATE TICKET
				// ==================================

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
					// Reuse existing ticket.
					ticketData = existingTicket
				}

				// ==================================
				// LOCK TICKET
				// ==================================

				if err := lockTicket(
					tx,
					ticketData.ID,
				); err != nil {
					return err
				}

				// ==================================
				// SAVE CUSTODIAN REQUEST
				// ==================================

				if err := s.saveCustodianRequest(
					tx,
					ticketData.ID,
					item.CustodianRequest,
				); err != nil {
					return fmt.Errorf(
						"item %d: failed to save custodian request: %w",
						index+1,
						err,
					)
				}

				// ==================================
				// SAVE DIGITECH REVIEWS
				// ==================================

				if err := s.saveDigitechReviews(
					tx,
					ticketData.ID,
					item.DigitechReviews,
				); err != nil {
					return fmt.Errorf(
						"item %d: failed to save digitech reviews: %w",
						index+1,
						err,
					)
				}

				// ==================================
				// CREATE RELEASE ITEM
				// ==================================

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

				// ==================================
				// BUILD RELEASE REPOSITORIES
				// ==================================

				repositories := buildRepositories(
					releaseData.ID,
					item.Repositories,
				)

				// ==================================
				// CREATE RELEASE REPOSITORIES
				// ==================================

				if err := repositoryRepo.CreateMany(
					repositories,
				); err != nil {
					return err
				}

				// ==================================
				// GET CREATED RELEASE
				// ==================================

				detail, err := s.getDetail(
					tx,
					releaseData.ID,
				)

				if err != nil {
					return err
				}

				result = append(
					result,
					*detail,
				)
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// ==========================================
// UPDATE RELEASE
// ==========================================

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

			// ==================================
			// GET EXISTING RELEASE ITEM
			// ==================================

			existingItem, err := itemRepository.
				FindByID(id)

			if err != nil {
				return err
			}

			// ==================================
			// LOCK TICKET
			// ==================================

			if err := lockTicket(
				tx,
				existingItem.TicketID,
			); err != nil {
				return err
			}

			// ==================================
			// GET EXISTING TICKET
			// ==================================

			existingTicket, err := ticketRepository.
				FindByID(existingItem.TicketID)

			if err != nil {
				return err
			}

			// ==================================
			// BUILD TICKET MODEL
			// ==================================

			ticketData := buildTicket(
				request.Ticket,
			)

			if ticketData.TicketCode != existingTicket.TicketCode ||
				ticketData.SourceID != existingTicket.SourceID {
				return ErrTicketIdentityChanged
			}

			ticketData.ID = existingTicket.ID

			// ==================================
			// UPDATE TICKET
			// ==================================

			if err := ticketRepository.Update(
				ticketData,
			); err != nil {
				return err
			}

			// ==================================
			// BUILD RELEASE ITEM
			// ==================================

			releaseData := buildReleaseItem(
				request.ReleaseItem,
				existingItem.TicketID,
				existingItem.CreatedByID,
			)

			releaseData.ID = existingItem.ID

			// ==================================
			// UPDATE RELEASE ITEM
			// ==================================

			if err := itemRepository.Update(
				releaseData,
			); err != nil {
				return err
			}

			// ==================================
			// SAVE CUSTODIAN REQUEST
			// ==================================

			if err := s.saveCustodianRequest(
				tx,
				existingItem.TicketID,
				request.CustodianRequest,
			); err != nil {
				return err
			}

			// ==================================
			// SAVE DIGITECH REVIEWS
			// ==================================

			if err := s.saveDigitechReviews(
				tx,
				existingItem.TicketID,
				request.DigitechReviews,
			); err != nil {
				return err
			}

			// ==================================
			// BUILD RELEASE REPOSITORIES
			// ==================================

			repositories := buildRepositories(
				existingItem.ID,
				request.Repositories,
			)

			// ==================================
			// REPLACE RELEASE REPOSITORIES
			// ==================================

			if err := repositoryRepo.Replace(
				existingItem.ID,
				repositories,
			); err != nil {
				return err
			}

			// ==================================
			// GET UPDATED RELEASE
			// ==================================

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

// ==========================================
// DELETE RELEASE
// ==========================================

func (s *Service) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	repository := release_item.NewRepository(
		s.db.WithContext(ctx),
	)

	return repository.Delete(id)
}