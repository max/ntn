package models

// RichText represents formatted text in Notion
type RichText struct {
	Type        string       `json:"type"` // text, mention, equation
	Text        *TextObject  `json:"text,omitempty"`
	Mention     *Mention     `json:"mention,omitempty"`
	Equation    *Equation    `json:"equation,omitempty"`
	Annotations *Annotations `json:"annotations,omitempty"`
	PlainText   string       `json:"plain_text"`
	Href        *string      `json:"href,omitempty"`
}

// TextObject contains the actual text content
type TextObject struct {
	Content string `json:"content"`
	Link    *Link  `json:"link,omitempty"`
}

// Link represents a URL link
type Link struct {
	URL string `json:"url"`
}

// Annotations contains text styling information
type Annotations struct {
	Bold          bool   `json:"bold"`
	Italic        bool   `json:"italic"`
	Strikethrough bool   `json:"strikethrough"`
	Underline     bool   `json:"underline"`
	Code          bool   `json:"code"`
	Color         string `json:"color"`
}

// Mention represents a mention of a user, page, database, date, or link preview
type Mention struct {
	Type        string       `json:"type"` // user, page, database, date, link_preview
	User        *User        `json:"user,omitempty"`
	Page        *IDRef       `json:"page,omitempty"`
	Database    *IDRef       `json:"database,omitempty"`
	Date        *DateValue   `json:"date,omitempty"`
	LinkPreview *LinkPreview `json:"link_preview,omitempty"`
}

// IDRef is a simple ID reference
type IDRef struct {
	ID string `json:"id"`
}

// LinkPreview represents a link preview mention
type LinkPreview struct {
	URL string `json:"url"`
}

// Equation represents a LaTeX equation
type Equation struct {
	Expression string `json:"expression"`
}

// PlainText extracts plain text from a slice of RichText
func PlainText(rt []RichText) string {
	var result string
	for _, r := range rt {
		result += r.PlainText
	}
	return result
}

// NewRichText creates a simple text RichText object
func NewRichText(content string) RichText {
	return RichText{
		Type: "text",
		Text: &TextObject{
			Content: content,
		},
		PlainText: content,
	}
}

// NewRichTextSlice creates a slice with a single text element
func NewRichTextSlice(content string) []RichText {
	return []RichText{NewRichText(content)}
}
