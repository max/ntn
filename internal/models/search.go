package models

import "encoding/json"

// SearchRequest represents a search API request
type SearchRequest struct {
	Query       string        `json:"query,omitempty"`
	Filter      *SearchFilter `json:"filter,omitempty"`
	Sort        *SearchSort   `json:"sort,omitempty"`
	StartCursor string        `json:"start_cursor,omitempty"`
	PageSize    int           `json:"page_size,omitempty"`
}

// SearchFilter filters search results by object type
type SearchFilter struct {
	Value    string `json:"value"`    // "page" or "database"
	Property string `json:"property"` // always "object"
}

// SearchSort defines search result ordering
type SearchSort struct {
	Direction string `json:"direction"` // "ascending" or "descending"
	Timestamp string `json:"timestamp"` // "last_edited_time"
}

// SearchResponse represents the search API response
type SearchResponse struct {
	Object     string            `json:"object"`
	Results    []json.RawMessage `json:"results"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// SearchResult can be either a Page or Database
type SearchResult struct {
	Object string `json:"object"` // "page" or "database"
	ID     string `json:"id"`
}

// NewPageFilter creates a filter for pages only
func NewPageFilter() *SearchFilter {
	return &SearchFilter{
		Value:    "page",
		Property: "object",
	}
}

// NewDatabaseFilter creates a filter for databases only
func NewDatabaseFilter() *SearchFilter {
	return &SearchFilter{
		Value:    "database",
		Property: "object",
	}
}

// NewSearchSort creates a sort by last edited time
func NewSearchSort(ascending bool) *SearchSort {
	dir := "descending"
	if ascending {
		dir = "ascending"
	}
	return &SearchSort{
		Direction: dir,
		Timestamp: "last_edited_time",
	}
}
