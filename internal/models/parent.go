package models

// Parent represents the parent of a page, database, or block
type Parent struct {
	Type       string  `json:"type"` // database_id, page_id, workspace, block_id
	DatabaseID *string `json:"database_id,omitempty"`
	PageID     *string `json:"page_id,omitempty"`
	BlockID    *string `json:"block_id,omitempty"`
	Workspace  bool    `json:"workspace,omitempty"`
}

// Icon represents an emoji or external icon
type Icon struct {
	Type     string   `json:"type"` // emoji, external, file
	Emoji    *string  `json:"emoji,omitempty"`
	External *FileRef `json:"external,omitempty"`
	File     *FileRef `json:"file,omitempty"`
}

// File represents a file object (cover images, attachments)
type File struct {
	Type     string     `json:"type"` // external, file
	Name     string     `json:"name,omitempty"`
	External *FileRef   `json:"external,omitempty"`
	File     *FileRef   `json:"file,omitempty"`
	Caption  []RichText `json:"caption,omitempty"`
}

// FileRef contains the URL for external or uploaded files
type FileRef struct {
	URL        string  `json:"url"`
	ExpiryTime *string `json:"expiry_time,omitempty"`
}

// NewDatabaseParent creates a parent reference for a database
func NewDatabaseParent(databaseID string) Parent {
	return Parent{
		Type:       "database_id",
		DatabaseID: &databaseID,
	}
}

// NewPageParent creates a parent reference for a page
func NewPageParent(pageID string) Parent {
	return Parent{
		Type:   "page_id",
		PageID: &pageID,
	}
}
