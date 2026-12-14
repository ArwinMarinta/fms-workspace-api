package documents

type CreateRequest struct {
	CategoryID int `json:"category_id" binding:"required,gt=0"`

	SourceID *int `json:"source_id" binding:"omitempty,gt=0"`

	Title string `json:"title" binding:"required,max=255"`

	DocumentURL string `json:"document_url" binding:"required,url,max=4000"`

	Description string `json:"description"`

	Tags []string `json:"tags" binding:"omitempty,max=50,unique,dive,required,max=100"`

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

	SourceID int `form:"source_id" binding:"omitempty,gt=0"`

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
	Items []Documentation `json:"items"`

	Pagination Pagination `json:"pagination"`
}
