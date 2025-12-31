package models

// PaginatedResponse is the common structure for paginated API responses
type PaginatedResponse struct {
	Object     string `json:"object"` // "list"
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// PaginationParams are common pagination parameters for requests
type PaginationParams struct {
	StartCursor string `json:"start_cursor,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
}
