package weekly_storage

import (
	"fms-workspace-api/application/features/storage/weekly_storage_item"

	"github.com/google/uuid"
)

type WeeklyStorageItemRequest struct {
	StorageID int `json:"storage_id" binding:"required,gt=0"`

	TotalGB *float64 `json:"total_gb" binding:"required,gt=0"`

	UsedGB *float64 `json:"used_gb" binding:"required,gte=0"`

	AvailableGB *float64 `json:"available_gb" binding:"required,gte=0"`

	Remarks string `json:"remarks"`
}

type CreateWeeklyStorageRequest struct {
	WeekID int `json:"week_id" binding:"required,gt=0"`

	Notes string `json:"notes"`

	Items []WeeklyStorageItemRequest `json:"items" binding:"required,min=1,max=100,dive"`
}

type UpdateWeeklyStorageRequest = CreateWeeklyStorageRequest

type WeeklyStorageQuery struct {
	WeekID int `form:"week_id" binding:"omitempty,gt=0"`

	Year int `form:"year" binding:"omitempty,min=2000,max=9999"`

	Page int `form:"page" binding:"omitempty,min=1,max=100000"`

	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

type StorageTrendQuery struct {
	StorageID int `form:"storage_id" binding:"omitempty,gt=0"`

	Year int `form:"year" binding:"omitempty,min=2000,max=9999"`
}

type WeeklyStorageItemResponse struct {
	weekly_storage_item.WeeklyStorageItem

	UsagePercentage float64 `json:"usage_percentage"`

	PreviousWeekID *int `json:"previous_week_id"`

	PreviousTotalGB *float64 `json:"previous_total_gb"`

	PreviousUsedGB *float64 `json:"previous_used_gb"`

	UsedGrowthGB *float64 `json:"used_growth_gb"`

	UsedGrowthPercentage *float64 `json:"used_growth_percentage"`

	CapacityGrowthGB *float64 `json:"capacity_growth_gb"`
}

type WeeklyStorageResponse struct {
	WeeklyStorage

	Items []WeeklyStorageItemResponse `json:"items"`
}

type Pagination struct {
	Page int `json:"page"`

	Limit int `json:"limit"`

	Total int64 `json:"total"`

	TotalPages int64 `json:"total_pages"`
}

type WeeklyStorageListResponse struct {
	Items []WeeklyStorageResponse `json:"items"`

	Pagination Pagination `json:"pagination"`
}

type StorageTrendItem struct {
	WeeklyStorageID uuid.UUID `json:"weekly_storage_id"`

	WeekID int `json:"week_id"`

	StorageID int `json:"storage_id"`

	TotalGB float64 `json:"total_gb"`

	UsedGB float64 `json:"used_gb"`

	AvailableGB float64 `json:"available_gb"`

	UsagePercentage float64 `json:"usage_percentage"`

	UsedGrowthGB *float64 `json:"used_growth_gb"`

	CapacityGrowthGB *float64 `json:"capacity_growth_gb"`

	PreviousWeekID *int `json:"previous_week_id"`
}
