package models

// Database represents a Notion database
type Database struct {
	Object         string                      `json:"object"` // "database"
	ID             string                      `json:"id"`
	CreatedTime    string                      `json:"created_time"`
	LastEditedTime string                      `json:"last_edited_time"`
	CreatedBy      User                        `json:"created_by"`
	LastEditedBy   User                        `json:"last_edited_by"`
	Title          []RichText                  `json:"title"`
	Description    []RichText                  `json:"description"`
	Icon           *Icon                       `json:"icon,omitempty"`
	Cover          *File                       `json:"cover,omitempty"`
	Properties     map[string]DatabaseProperty `json:"properties"`
	Parent         Parent                      `json:"parent"`
	URL            string                      `json:"url"`
	PublicURL      *string                     `json:"public_url,omitempty"`
	Archived       bool                        `json:"archived"`
	InTrash        bool                        `json:"in_trash"`
	IsInline       bool                        `json:"is_inline"`
}

// DatabaseQueryRequest represents a database query request
type DatabaseQueryRequest struct {
	Filter      *Filter `json:"filter,omitempty"`
	Sorts       []Sort  `json:"sorts,omitempty"`
	StartCursor string  `json:"start_cursor,omitempty"`
	PageSize    int     `json:"page_size,omitempty"`
}

// DatabaseQueryResponse represents a database query response
type DatabaseQueryResponse struct {
	Object     string `json:"object"`
	Results    []Page `json:"results"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// Filter represents a database query filter (supports compound and property filters)
type Filter struct {
	And      []Filter `json:"and,omitempty"`
	Or       []Filter `json:"or,omitempty"`
	Property string   `json:"property,omitempty"`

	// Property type filters
	Checkbox    *CheckboxFilter    `json:"checkbox,omitempty"`
	Date        *DateFilter        `json:"date,omitempty"`
	Files       *FilesFilter       `json:"files,omitempty"`
	MultiSelect *MultiSelectFilter `json:"multi_select,omitempty"`
	Number      *NumberFilter      `json:"number,omitempty"`
	People      *PeopleFilter      `json:"people,omitempty"`
	Relation    *RelationFilter    `json:"relation,omitempty"`
	RichText    *TextFilter        `json:"rich_text,omitempty"`
	Select      *SelectFilter      `json:"select,omitempty"`
	Status      *SelectFilter      `json:"status,omitempty"`
	Title       *TextFilter        `json:"title,omitempty"`
	URL         *TextFilter        `json:"url,omitempty"`
	Email       *TextFilter        `json:"email,omitempty"`
	PhoneNumber *TextFilter        `json:"phone_number,omitempty"`
	Timestamp   *TimestampFilter   `json:"timestamp,omitempty"`
	ID          *TextFilter        `json:"unique_id,omitempty"`
}

// CheckboxFilter for checkbox properties
type CheckboxFilter struct {
	Equals       *bool `json:"equals,omitempty"`
	DoesNotEqual *bool `json:"does_not_equal,omitempty"`
}

// DateFilter for date properties
type DateFilter struct {
	Equals     *string   `json:"equals,omitempty"`
	Before     *string   `json:"before,omitempty"`
	After      *string   `json:"after,omitempty"`
	OnOrBefore *string   `json:"on_or_before,omitempty"`
	OnOrAfter  *string   `json:"on_or_after,omitempty"`
	PastWeek   *struct{} `json:"past_week,omitempty"`
	PastMonth  *struct{} `json:"past_month,omitempty"`
	PastYear   *struct{} `json:"past_year,omitempty"`
	NextWeek   *struct{} `json:"next_week,omitempty"`
	NextMonth  *struct{} `json:"next_month,omitempty"`
	NextYear   *struct{} `json:"next_year,omitempty"`
	IsEmpty    *bool     `json:"is_empty,omitempty"`
	IsNotEmpty *bool     `json:"is_not_empty,omitempty"`
}

// FilesFilter for files properties
type FilesFilter struct {
	IsEmpty    *bool `json:"is_empty,omitempty"`
	IsNotEmpty *bool `json:"is_not_empty,omitempty"`
}

// MultiSelectFilter for multi_select properties
type MultiSelectFilter struct {
	Contains       *string `json:"contains,omitempty"`
	DoesNotContain *string `json:"does_not_contain,omitempty"`
	IsEmpty        *bool   `json:"is_empty,omitempty"`
	IsNotEmpty     *bool   `json:"is_not_empty,omitempty"`
}

// NumberFilter for number properties
type NumberFilter struct {
	Equals               *float64 `json:"equals,omitempty"`
	DoesNotEqual         *float64 `json:"does_not_equal,omitempty"`
	GreaterThan          *float64 `json:"greater_than,omitempty"`
	LessThan             *float64 `json:"less_than,omitempty"`
	GreaterThanOrEqualTo *float64 `json:"greater_than_or_equal_to,omitempty"`
	LessThanOrEqualTo    *float64 `json:"less_than_or_equal_to,omitempty"`
	IsEmpty              *bool    `json:"is_empty,omitempty"`
	IsNotEmpty           *bool    `json:"is_not_empty,omitempty"`
}

// PeopleFilter for people properties
type PeopleFilter struct {
	Contains       *string `json:"contains,omitempty"`
	DoesNotContain *string `json:"does_not_contain,omitempty"`
	IsEmpty        *bool   `json:"is_empty,omitempty"`
	IsNotEmpty     *bool   `json:"is_not_empty,omitempty"`
}

// RelationFilter for relation properties
type RelationFilter struct {
	Contains       *string `json:"contains,omitempty"`
	DoesNotContain *string `json:"does_not_contain,omitempty"`
	IsEmpty        *bool   `json:"is_empty,omitempty"`
	IsNotEmpty     *bool   `json:"is_not_empty,omitempty"`
}

// TextFilter for text-based properties (rich_text, title, url, email, phone_number)
type TextFilter struct {
	Equals         *string `json:"equals,omitempty"`
	DoesNotEqual   *string `json:"does_not_equal,omitempty"`
	Contains       *string `json:"contains,omitempty"`
	DoesNotContain *string `json:"does_not_contain,omitempty"`
	StartsWith     *string `json:"starts_with,omitempty"`
	EndsWith       *string `json:"ends_with,omitempty"`
	IsEmpty        *bool   `json:"is_empty,omitempty"`
	IsNotEmpty     *bool   `json:"is_not_empty,omitempty"`
}

// SelectFilter for select and status properties
type SelectFilter struct {
	Equals       *string `json:"equals,omitempty"`
	DoesNotEqual *string `json:"does_not_equal,omitempty"`
	IsEmpty      *bool   `json:"is_empty,omitempty"`
	IsNotEmpty   *bool   `json:"is_not_empty,omitempty"`
}

// TimestampFilter for created_time and last_edited_time
type TimestampFilter struct {
	Timestamp string      `json:"timestamp"` // "created_time" or "last_edited_time"
	Date      *DateFilter `json:"date,omitempty"`
}

// Sort defines sorting for database queries
type Sort struct {
	Property  string `json:"property,omitempty"`
	Timestamp string `json:"timestamp,omitempty"` // "created_time" or "last_edited_time"
	Direction string `json:"direction"`           // "ascending" or "descending"
}

// GetTitle returns the database title as plain text
func (d *Database) GetTitle() string {
	return PlainText(d.Title)
}

// GetDescription returns the database description as plain text
func (d *Database) GetDescription() string {
	return PlainText(d.Description)
}
