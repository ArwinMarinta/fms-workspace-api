package feature_historical

import (
	"fms-workspace-api/application/features/feature_historical_revision"

	"github.com/google/uuid"
)

type RevisionRequest struct {
	Title string `json:"title" binding:"required,max=255"`

	Description string `json:"description" binding:"required"`

	ChangeSummary string `json:"change_summary"`

	Reason string `json:"reason"`

	RequesterTypeID uint `json:"requester_type_id" binding:"required"`

	RequesterName string `json:"requester_name" binding:"max=255"`

	RequestDate *string `json:"request_date"`

	TicketID *uuid.UUID `json:"ticket_id"`

	ReferenceURL string `json:"reference_url" binding:"omitempty,url"`
}

type CreateFeatureHistoricalRequest struct {
	SourceID uint `json:"source_id" binding:"required"`

	ModuleID uint `json:"module_id" binding:"required"`

	Name string `json:"name" binding:"required,max=255"`

	RevisionRequest
}

type UpdateFeatureHistoricalRequest struct {
	SourceID *uint `json:"source_id"`

	ModuleID *uint `json:"module_id"`

	Name *string `json:"name" binding:"omitempty,max=255"`

	IsActive *bool `json:"is_active"`
}

type CreateRevisionRequest struct {
	BaseVersion uint `json:"base_version" binding:"required"`

	RevisionRequest
}

type FindAllRequest struct {
	Search string `form:"search"`

	SourceID uint `form:"source_id"`

	ModuleID uint `form:"module_id"`

	IsActive *bool `form:"is_active"`
}

type FeatureHistoricalDetailResponse struct {
	FeatureHistorical

	CurrentRevision feature_historical_revision.FeatureHistoricalRevision `json:"current_revision"`
}