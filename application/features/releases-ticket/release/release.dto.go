package release

import (
	"fms-workspace-api/application/features/releases-ticket/custodian_request"
	"fms-workspace-api/application/features/releases-ticket/digitech_review"
	"fms-workspace-api/application/features/releases-ticket/release_item"
	"fms-workspace-api/application/features/releases-ticket/release_repository"
)

// ==========================================
// TICKET REQUEST
// ==========================================

type TicketRequest struct {
	TicketCode string `json:"ticket_code" binding:"required,max=100"`

	Title string `json:"title" binding:"required,max=1000"`

	SourceID int `json:"source_id" binding:"required,gt=0"`

	SprintID *int `json:"sprint_id" binding:"omitempty,gt=0"`

	ModuleIDs []int `json:"module_ids" binding:"required,min=1,unique,dive,gt=0"`

	DeveloperIDs []int `json:"developer_ids" binding:"required,min=1,unique,dive,gt=0"`

	TicketLink string `json:"ticket_link" binding:"omitempty,url"`

	FeatureDescription string `json:"feature_description"`

	Background string `json:"background"`
}

// ==========================================
// CUSTODIAN REQUEST
// ==========================================

type CustodianRequestDTO struct {
	PriorityID *int `json:"priority_id" binding:"omitempty,gt=0"`

	RequestToID *int `json:"request_to_id" binding:"omitempty,gt=0"`

	RequestViaID *int `json:"request_via_id" binding:"omitempty,gt=0"`
}

// ==========================================
// DIGITECH REVIEW REQUEST
// ==========================================

type DigitechReviewRequest struct {
	ID string `json:"id" binding:"omitempty,uuid"`

	ReviewDate *string `json:"review_date" binding:"omitempty,datetime=2006-01-02"`

	ReviewerID *int `json:"reviewer_id" binding:"omitempty,gt=0"`

	ReviewStatusID *int `json:"review_status_id" binding:"omitempty,gt=0"`

	Feedback string `json:"feedback"`
}

// ==========================================
// RELEASE ITEM REQUEST
// ==========================================

type ReleaseItemRequest struct {
	ReleaseDate string `json:"release_date" binding:"required,datetime=2006-01-02"`

	ReleaseTime string `json:"release_time" binding:"omitempty,datetime=15:04"`

	ReleaseTypeIDs []int `json:"release_type_ids" binding:"required,min=1,unique,dive,gt=0"`

	ReleasedByID int `json:"released_by_id" binding:"required,gt=0"`

	QAStatusID *int `json:"qa_status_id" binding:"omitempty,gt=0"`

	ReleaseStatusID int `json:"release_status_id" binding:"required,gt=0"`

	Impact string `json:"impact"`

	Remarks string `json:"remarks"`
}

// ==========================================
// RELEASE REPOSITORY REQUEST
// ==========================================

type ReleaseRepositoryRequest struct {
	RepositoryID int `json:"repository_id" binding:"required,gt=0"`

	Tags []string `json:"tags" binding:"omitempty,max=100,unique,dive,required,max=255"`

	MergeRequests []string `json:"merge_requests" binding:"omitempty,max=100,unique,dive,required,url"`

	ReleaseStatusID *int `json:"release_status_id" binding:"omitempty,gt=0"`

	Remarks string `json:"remarks"`
}

// ==========================================
// RELEASE REQUEST
// ==========================================

type ReleaseRequest struct {
	Ticket TicketRequest `json:"ticket" binding:"required"`

	CustodianRequest *CustodianRequestDTO `json:"custodian_request"`

	DigitechReviews []DigitechReviewRequest `json:"digitech_reviews" binding:"omitempty,max=100,dive"`

	ReleaseItem ReleaseItemRequest `json:"release_item" binding:"required"`

	Repositories []ReleaseRepositoryRequest `json:"repositories" binding:"required,min=1,max=50,dive"`
}

// ==========================================
// CREATE RELEASE REQUEST
// ==========================================

type CreateReleaseRequest struct {
	Items []ReleaseRequest `json:"items" binding:"required,min=1,max=100,dive"`
}

// ==========================================
// UPDATE RELEASE REQUEST
// ==========================================

type UpdateReleaseRequest = ReleaseRequest

// ==========================================
// RELEASE QUERY
// ==========================================

type ReleaseQuery struct {
	Search string `form:"search"`

	SourceID int `form:"source_id" binding:"omitempty,gt=0"`

	SprintID int `form:"sprint_id" binding:"omitempty,gt=0"`

	ReleaseStatusID int `form:"release_status_id" binding:"omitempty,gt=0"`

	DeveloperID int `form:"developer_id" binding:"omitempty,gt=0"`

	StartDate string `form:"start_date" binding:"omitempty,datetime=2006-01-02"`

	EndDate string `form:"end_date" binding:"omitempty,datetime=2006-01-02"`

	Page int `form:"page" binding:"omitempty,min=1"`

	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

// ==========================================
// RELEASE DETAIL RESPONSE
// ==========================================

type ReleaseDetailResponse struct {
	release_item.ReleaseItem

	CustodianRequest *custodian_request.CustodianRequest `json:"custodian_request"`

	DigitechReviews []digitech_review.DigitechReview `json:"digitech_reviews"`

	Repositories []release_repository.ReleaseRepository `json:"repositories"`
}

// ==========================================
// RELEASE LIST ITEM RESPONSE
// ==========================================

type ReleaseListItemResponse = ReleaseDetailResponse

// ==========================================
// PAGINATION
// ==========================================

type Pagination struct {
	Page int `json:"page"`

	Limit int `json:"limit"`

	Total int64 `json:"total"`

	TotalPages int64 `json:"total_pages"`
}

// ==========================================
// RELEASE LIST RESPONSE
// ==========================================

type ReleaseListResponse struct {
	Items []ReleaseListItemResponse `json:"items"`

	Pagination Pagination `json:"pagination"`
}