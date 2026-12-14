package quick_access

type CreateRequest struct {
	CategoryID int `json:"category_id" binding:"required,gt=0"`

	Name string `json:"name" binding:"required,max=255"`

	URL string `json:"url" binding:"required,url,max=4000"`

	Description string `json:"description"`

	Icon string `json:"icon" binding:"omitempty,max=100"`

	SortOrder int `json:"sort_order" binding:"gte=0"`

	IsFavorite bool `json:"is_favorite"`

	IsActive *bool `json:"is_active" binding:"required"`
}

type UpdateRequest = CreateRequest

type FavoriteRequest struct {
	IsFavorite *bool `json:"is_favorite" binding:"required"`
}

type Query struct {
	Search string `form:"search" binding:"omitempty,max=255"`

	CategoryID int `form:"category_id" binding:"omitempty,gt=0"`

	IsFavorite *bool `form:"is_favorite"`

	IsActive *bool `form:"is_active"`

	Page int `form:"page" binding:"omitempty,min=1,max=100000"`

	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

type Pagination struct {
	Page int `json:"page"`

	Limit int `json:"limit"`

	Total int64 `json:"total"`

	TotalPages int64 `json:"total_pages"`
}

type ListResponse struct {
	Items []QuickAccessTool `json:"items"`

	Pagination Pagination `json:"pagination"`
}
