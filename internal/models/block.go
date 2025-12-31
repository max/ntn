package models

// Block represents a Notion block
type Block struct {
	Object         string  `json:"object,omitempty"` // "block"
	ID             string  `json:"id,omitempty"`
	Parent         *Parent `json:"parent,omitempty"`
	Type           string  `json:"type,omitempty"`
	CreatedTime    string  `json:"created_time,omitempty"`
	LastEditedTime string  `json:"last_edited_time,omitempty"`
	CreatedBy      *User   `json:"created_by,omitempty"`
	LastEditedBy   *User   `json:"last_edited_by,omitempty"`
	HasChildren    bool    `json:"has_children,omitempty"`
	Archived       bool    `json:"archived,omitempty"`
	InTrash        bool    `json:"in_trash,omitempty"`

	// Type-specific content (only one populated based on Type)
	Paragraph        *ParagraphBlock       `json:"paragraph,omitempty"`
	Heading1         *HeadingBlock         `json:"heading_1,omitempty"`
	Heading2         *HeadingBlock         `json:"heading_2,omitempty"`
	Heading3         *HeadingBlock         `json:"heading_3,omitempty"`
	BulletedListItem *ListItemBlock        `json:"bulleted_list_item,omitempty"`
	NumberedListItem *ListItemBlock        `json:"numbered_list_item,omitempty"`
	ToDo             *ToDoBlock            `json:"to_do,omitempty"`
	Toggle           *ToggleBlock          `json:"toggle,omitempty"`
	Code             *CodeBlock            `json:"code,omitempty"`
	Quote            *QuoteBlock           `json:"quote,omitempty"`
	Callout          *CalloutBlock         `json:"callout,omitempty"`
	Divider          *DividerBlock         `json:"divider,omitempty"`
	TableOfContents  *TableOfContentsBlock `json:"table_of_contents,omitempty"`
	Breadcrumb       *BreadcrumbBlock      `json:"breadcrumb,omitempty"`
	ColumnList       *ColumnListBlock      `json:"column_list,omitempty"`
	Column           *ColumnBlock          `json:"column,omitempty"`
	Image            *FileBlock            `json:"image,omitempty"`
	Video            *FileBlock            `json:"video,omitempty"`
	Audio            *FileBlock            `json:"audio,omitempty"`
	File             *FileBlock            `json:"file,omitempty"`
	PDF              *FileBlock            `json:"pdf,omitempty"`
	Bookmark         *BookmarkBlock        `json:"bookmark,omitempty"`
	Embed            *EmbedBlock           `json:"embed,omitempty"`
	LinkPreview      *LinkPreviewBlock     `json:"link_preview,omitempty"`
	ChildPage        *ChildPageBlock       `json:"child_page,omitempty"`
	ChildDatabase    *ChildDatabaseBlock   `json:"child_database,omitempty"`
	SyncedBlock      *SyncedBlockBlock     `json:"synced_block,omitempty"`
	Template         *TemplateBlock        `json:"template,omitempty"`
	Table            *TableBlock           `json:"table,omitempty"`
	TableRow         *TableRowBlock        `json:"table_row,omitempty"`
	Equation         *EquationBlock        `json:"equation,omitempty"`
}

// ParagraphBlock contains paragraph content
type ParagraphBlock struct {
	RichText []RichText `json:"rich_text"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// HeadingBlock contains heading content
type HeadingBlock struct {
	RichText     []RichText `json:"rich_text"`
	Color        string     `json:"color,omitempty"`
	IsToggleable bool       `json:"is_toggleable"`
	Children     []Block    `json:"children,omitempty"`
}

// ListItemBlock contains list item content
type ListItemBlock struct {
	RichText []RichText `json:"rich_text"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// ToDoBlock contains to-do item content
type ToDoBlock struct {
	RichText []RichText `json:"rich_text"`
	Checked  bool       `json:"checked"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// ToggleBlock contains toggle content
type ToggleBlock struct {
	RichText []RichText `json:"rich_text"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// CodeBlock contains code content
type CodeBlock struct {
	RichText []RichText `json:"rich_text"`
	Caption  []RichText `json:"caption,omitempty"`
	Language string     `json:"language"`
}

// QuoteBlock contains quote content
type QuoteBlock struct {
	RichText []RichText `json:"rich_text"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// CalloutBlock contains callout content
type CalloutBlock struct {
	RichText []RichText `json:"rich_text"`
	Icon     *Icon      `json:"icon,omitempty"`
	Color    string     `json:"color,omitempty"`
	Children []Block    `json:"children,omitempty"`
}

// DividerBlock is an empty divider
type DividerBlock struct{}

// TableOfContentsBlock contains table of contents config
type TableOfContentsBlock struct {
	Color string `json:"color,omitempty"`
}

// BreadcrumbBlock is an empty breadcrumb
type BreadcrumbBlock struct{}

// ColumnListBlock contains column list (no additional fields, children are columns)
type ColumnListBlock struct {
	Children []Block `json:"children,omitempty"`
}

// ColumnBlock contains column content
type ColumnBlock struct {
	Children []Block `json:"children,omitempty"`
}

// FileBlock contains file/media content
type FileBlock struct {
	Type     string     `json:"type"` // "external" or "file"
	External *FileRef   `json:"external,omitempty"`
	File     *FileRef   `json:"file,omitempty"`
	Caption  []RichText `json:"caption,omitempty"`
	Name     string     `json:"name,omitempty"`
}

// BookmarkBlock contains bookmark content
type BookmarkBlock struct {
	URL     string     `json:"url"`
	Caption []RichText `json:"caption,omitempty"`
}

// EmbedBlock contains embed content
type EmbedBlock struct {
	URL string `json:"url"`
}

// LinkPreviewBlock contains link preview content
type LinkPreviewBlock struct {
	URL string `json:"url"`
}

// ChildPageBlock contains child page reference
type ChildPageBlock struct {
	Title string `json:"title"`
}

// ChildDatabaseBlock contains child database reference
type ChildDatabaseBlock struct {
	Title string `json:"title"`
}

// SyncedBlockBlock contains synced block content
type SyncedBlockBlock struct {
	SyncedFrom *SyncedFrom `json:"synced_from"`
	Children   []Block     `json:"children,omitempty"`
}

// SyncedFrom references the original synced block
type SyncedFrom struct {
	Type    string `json:"type"` // "block_id"
	BlockID string `json:"block_id"`
}

// TemplateBlock contains template content
type TemplateBlock struct {
	RichText []RichText `json:"rich_text"`
	Children []Block    `json:"children,omitempty"`
}

// TableBlock contains table configuration
type TableBlock struct {
	TableWidth      int     `json:"table_width"`
	HasColumnHeader bool    `json:"has_column_header"`
	HasRowHeader    bool    `json:"has_row_header"`
	Children        []Block `json:"children,omitempty"`
}

// TableRowBlock contains table row cells
type TableRowBlock struct {
	Cells [][]RichText `json:"cells"`
}

// EquationBlock contains equation content
type EquationBlock struct {
	Expression string `json:"expression"`
}

// BlocksListResponse represents a paginated list of blocks
type BlocksListResponse struct {
	Object     string  `json:"object"`
	Results    []Block `json:"results"`
	NextCursor string  `json:"next_cursor,omitempty"`
	HasMore    bool    `json:"has_more"`
}

// BlockAppendRequest represents a request to append children to a block
type BlockAppendRequest struct {
	Children []Block `json:"children"`
	After    string  `json:"after,omitempty"` // Block ID to insert after
}

// Helper functions for creating blocks

// NewParagraphBlock creates a paragraph block
func NewParagraphBlock(text string) Block {
	return Block{
		Object: "block",
		Type:   "paragraph",
		Paragraph: &ParagraphBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewHeading1Block creates a heading_1 block
func NewHeading1Block(text string) Block {
	return Block{
		Object: "block",
		Type:   "heading_1",
		Heading1: &HeadingBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewHeading2Block creates a heading_2 block
func NewHeading2Block(text string) Block {
	return Block{
		Object: "block",
		Type:   "heading_2",
		Heading2: &HeadingBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewHeading3Block creates a heading_3 block
func NewHeading3Block(text string) Block {
	return Block{
		Object: "block",
		Type:   "heading_3",
		Heading3: &HeadingBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewBulletedListItemBlock creates a bulleted_list_item block
func NewBulletedListItemBlock(text string) Block {
	return Block{
		Object: "block",
		Type:   "bulleted_list_item",
		BulletedListItem: &ListItemBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewNumberedListItemBlock creates a numbered_list_item block
func NewNumberedListItemBlock(text string) Block {
	return Block{
		Object: "block",
		Type:   "numbered_list_item",
		NumberedListItem: &ListItemBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewToDoBlock creates a to_do block
func NewToDoBlock(text string, checked bool) Block {
	return Block{
		Object: "block",
		Type:   "to_do",
		ToDo: &ToDoBlock{
			RichText: NewRichTextSlice(text),
			Checked:  checked,
		},
	}
}

// NewCodeBlock creates a code block
func NewCodeBlock(code, language string) Block {
	return Block{
		Object: "block",
		Type:   "code",
		Code: &CodeBlock{
			RichText: NewRichTextSlice(code),
			Language: language,
		},
	}
}

// NewQuoteBlock creates a quote block
func NewQuoteBlock(text string) Block {
	return Block{
		Object: "block",
		Type:   "quote",
		Quote: &QuoteBlock{
			RichText: NewRichTextSlice(text),
		},
	}
}

// NewDividerBlock creates a divider block
func NewDividerBlock() Block {
	return Block{
		Object:  "block",
		Type:    "divider",
		Divider: &DividerBlock{},
	}
}

// NewBookmarkBlock creates a bookmark block
func NewBookmarkBlock(url string) Block {
	return Block{
		Object: "block",
		Type:   "bookmark",
		Bookmark: &BookmarkBlock{
			URL: url,
		},
	}
}
