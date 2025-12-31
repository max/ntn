package models

// Page represents a Notion page
type Page struct {
	Object         string              `json:"object"` // "page"
	ID             string              `json:"id"`
	CreatedTime    string              `json:"created_time"`
	LastEditedTime string              `json:"last_edited_time"`
	CreatedBy      User                `json:"created_by"`
	LastEditedBy   User                `json:"last_edited_by"`
	Archived       bool                `json:"archived"`
	InTrash        bool                `json:"in_trash"`
	Icon           *Icon               `json:"icon,omitempty"`
	Cover          *File               `json:"cover,omitempty"`
	Properties     map[string]Property `json:"properties"`
	Parent         Parent              `json:"parent"`
	URL            string              `json:"url"`
	PublicURL      *string             `json:"public_url,omitempty"`
}

// PageCreateRequest represents a request to create a page
type PageCreateRequest struct {
	Parent     Parent              `json:"parent"`
	Properties map[string]Property `json:"properties"`
	Children   []Block             `json:"children,omitempty"`
	Icon       *Icon               `json:"icon,omitempty"`
	Cover      *File               `json:"cover,omitempty"`
}

// PageUpdateRequest represents a request to update a page
type PageUpdateRequest struct {
	Properties map[string]Property `json:"properties,omitempty"`
	Archived   *bool               `json:"archived,omitempty"`
	InTrash    *bool               `json:"in_trash,omitempty"`
	Icon       *Icon               `json:"icon,omitempty"`
	Cover      *File               `json:"cover,omitempty"`
}

// Title returns the page title from properties
func (p *Page) Title() string {
	for _, prop := range p.Properties {
		if prop.Type == "title" && len(prop.Title) > 0 {
			return PlainText(prop.Title)
		}
	}
	return ""
}

// PagesListResponse represents a paginated list of pages
type PagesListResponse struct {
	Object     string `json:"object"`
	Results    []Page `json:"results"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}
