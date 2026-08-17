package common

// PaginationParam holds parameters for paginated requests.
type PaginationParam struct {
	PageSize   int `json:"page_size"`
	PageNumber int `json:"page_number"`
}

// DefaultPagination returns default pagination parameters.
func DefaultPagination() PaginationParam {
	return PaginationParam{
		PageSize:   10,
		PageNumber: 1,
	}
}
