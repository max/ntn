package models

import (
	"encoding/json"
	"testing"
)

func TestRichTextPlainText(t *testing.T) {
	tests := []struct {
		name     string
		input    []RichText
		expected string
	}{
		{
			name:     "empty slice",
			input:    []RichText{},
			expected: "",
		},
		{
			name: "single text",
			input: []RichText{
				{PlainText: "Hello"},
			},
			expected: "Hello",
		},
		{
			name: "multiple texts",
			input: []RichText{
				{PlainText: "Hello, "},
				{PlainText: "World!"},
			},
			expected: "Hello, World!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PlainText(tt.input)
			if result != tt.expected {
				t.Errorf("PlainText() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestNewRichText(t *testing.T) {
	rt := NewRichText("Hello")

	if rt.Type != "text" {
		t.Errorf("Type = %q, want %q", rt.Type, "text")
	}
	if rt.Text == nil {
		t.Fatal("Text is nil")
	}
	if rt.Text.Content != "Hello" {
		t.Errorf("Text.Content = %q, want %q", rt.Text.Content, "Hello")
	}
	if rt.PlainText != "Hello" {
		t.Errorf("PlainText = %q, want %q", rt.PlainText, "Hello")
	}
}

func TestNewRichTextSlice(t *testing.T) {
	slice := NewRichTextSlice("Test")

	if len(slice) != 1 {
		t.Fatalf("len(slice) = %d, want 1", len(slice))
	}
	if slice[0].PlainText != "Test" {
		t.Errorf("PlainText = %q, want %q", slice[0].PlainText, "Test")
	}
}

func TestPropertyHelpers(t *testing.T) {
	t.Run("NewTitleProperty", func(t *testing.T) {
		prop := NewTitleProperty("My Title")
		if prop.Type != "title" {
			t.Errorf("Type = %q, want %q", prop.Type, "title")
		}
		if len(prop.Title) != 1 {
			t.Fatalf("len(Title) = %d, want 1", len(prop.Title))
		}
		if prop.Title[0].PlainText != "My Title" {
			t.Errorf("Title PlainText = %q, want %q", prop.Title[0].PlainText, "My Title")
		}
	})

	t.Run("NewNumberProperty", func(t *testing.T) {
		prop := NewNumberProperty(42.5)
		if prop.Type != "number" {
			t.Errorf("Type = %q, want %q", prop.Type, "number")
		}
		if prop.Number == nil || *prop.Number != 42.5 {
			t.Errorf("Number = %v, want 42.5", prop.Number)
		}
	})

	t.Run("NewCheckboxProperty", func(t *testing.T) {
		prop := NewCheckboxProperty(true)
		if prop.Type != "checkbox" {
			t.Errorf("Type = %q, want %q", prop.Type, "checkbox")
		}
		if prop.Checkbox == nil || *prop.Checkbox != true {
			t.Errorf("Checkbox = %v, want true", prop.Checkbox)
		}
	})

	t.Run("NewSelectProperty", func(t *testing.T) {
		prop := NewSelectProperty("Option A")
		if prop.Type != "select" {
			t.Errorf("Type = %q, want %q", prop.Type, "select")
		}
		if prop.Select == nil || prop.Select.Name != "Option A" {
			t.Errorf("Select.Name = %v, want 'Option A'", prop.Select)
		}
	})

	t.Run("NewMultiSelectProperty", func(t *testing.T) {
		prop := NewMultiSelectProperty("A", "B", "C")
		if prop.Type != "multi_select" {
			t.Errorf("Type = %q, want %q", prop.Type, "multi_select")
		}
		if len(prop.MultiSelect) != 3 {
			t.Fatalf("len(MultiSelect) = %d, want 3", len(prop.MultiSelect))
		}
		if prop.MultiSelect[0].Name != "A" {
			t.Errorf("MultiSelect[0].Name = %q, want 'A'", prop.MultiSelect[0].Name)
		}
	})

	t.Run("NewDateProperty", func(t *testing.T) {
		end := "2024-01-31"
		prop := NewDateProperty("2024-01-01", &end)
		if prop.Type != "date" {
			t.Errorf("Type = %q, want %q", prop.Type, "date")
		}
		if prop.Date == nil {
			t.Fatal("Date is nil")
		}
		if prop.Date.Start != "2024-01-01" {
			t.Errorf("Date.Start = %q, want '2024-01-01'", prop.Date.Start)
		}
		if prop.Date.End == nil || *prop.Date.End != "2024-01-31" {
			t.Errorf("Date.End = %v, want '2024-01-31'", prop.Date.End)
		}
	})

	t.Run("NewURLProperty", func(t *testing.T) {
		prop := NewURLProperty("https://example.com")
		if prop.Type != "url" {
			t.Errorf("Type = %q, want %q", prop.Type, "url")
		}
		if prop.URL == nil || *prop.URL != "https://example.com" {
			t.Errorf("URL = %v, want 'https://example.com'", prop.URL)
		}
	})

	t.Run("NewRelationProperty", func(t *testing.T) {
		prop := NewRelationProperty("page-1", "page-2")
		if prop.Type != "relation" {
			t.Errorf("Type = %q, want %q", prop.Type, "relation")
		}
		if len(prop.Relation) != 2 {
			t.Fatalf("len(Relation) = %d, want 2", len(prop.Relation))
		}
		if prop.Relation[0].ID != "page-1" {
			t.Errorf("Relation[0].ID = %q, want 'page-1'", prop.Relation[0].ID)
		}
	})
}

func TestBlockHelpers(t *testing.T) {
	t.Run("NewParagraphBlock", func(t *testing.T) {
		block := NewParagraphBlock("Hello world")
		if block.Type != "paragraph" {
			t.Errorf("Type = %q, want %q", block.Type, "paragraph")
		}
		if block.Paragraph == nil {
			t.Fatal("Paragraph is nil")
		}
		if PlainText(block.Paragraph.RichText) != "Hello world" {
			t.Errorf("Paragraph text = %q, want 'Hello world'", PlainText(block.Paragraph.RichText))
		}
	})

	t.Run("NewHeading1Block", func(t *testing.T) {
		block := NewHeading1Block("Heading")
		if block.Type != "heading_1" {
			t.Errorf("Type = %q, want %q", block.Type, "heading_1")
		}
		if block.Heading1 == nil {
			t.Fatal("Heading1 is nil")
		}
	})

	t.Run("NewToDoBlock", func(t *testing.T) {
		block := NewToDoBlock("Task", true)
		if block.Type != "to_do" {
			t.Errorf("Type = %q, want %q", block.Type, "to_do")
		}
		if block.ToDo == nil {
			t.Fatal("ToDo is nil")
		}
		if !block.ToDo.Checked {
			t.Error("ToDo.Checked = false, want true")
		}
	})

	t.Run("NewCodeBlock", func(t *testing.T) {
		block := NewCodeBlock("fmt.Println()", "go")
		if block.Type != "code" {
			t.Errorf("Type = %q, want %q", block.Type, "code")
		}
		if block.Code == nil {
			t.Fatal("Code is nil")
		}
		if block.Code.Language != "go" {
			t.Errorf("Code.Language = %q, want 'go'", block.Code.Language)
		}
	})

	t.Run("NewDividerBlock", func(t *testing.T) {
		block := NewDividerBlock()
		if block.Type != "divider" {
			t.Errorf("Type = %q, want %q", block.Type, "divider")
		}
	})
}

func TestParentHelpers(t *testing.T) {
	t.Run("NewDatabaseParent", func(t *testing.T) {
		parent := NewDatabaseParent("db-123")
		if parent.Type != "database_id" {
			t.Errorf("Type = %q, want %q", parent.Type, "database_id")
		}
		if parent.DatabaseID == nil || *parent.DatabaseID != "db-123" {
			t.Errorf("DatabaseID = %v, want 'db-123'", parent.DatabaseID)
		}
	})

	t.Run("NewPageParent", func(t *testing.T) {
		parent := NewPageParent("page-456")
		if parent.Type != "page_id" {
			t.Errorf("Type = %q, want %q", parent.Type, "page_id")
		}
		if parent.PageID == nil || *parent.PageID != "page-456" {
			t.Errorf("PageID = %v, want 'page-456'", parent.PageID)
		}
	})
}

func TestSearchFilters(t *testing.T) {
	t.Run("NewPageFilter", func(t *testing.T) {
		filter := NewPageFilter()
		if filter.Value != "page" {
			t.Errorf("Value = %q, want 'page'", filter.Value)
		}
		if filter.Property != "object" {
			t.Errorf("Property = %q, want 'object'", filter.Property)
		}
	})

	t.Run("NewDatabaseFilter", func(t *testing.T) {
		filter := NewDatabaseFilter()
		if filter.Value != "database" {
			t.Errorf("Value = %q, want 'database'", filter.Value)
		}
	})

	t.Run("NewSearchSort ascending", func(t *testing.T) {
		sort := NewSearchSort(true)
		if sort.Direction != "ascending" {
			t.Errorf("Direction = %q, want 'ascending'", sort.Direction)
		}
	})

	t.Run("NewSearchSort descending", func(t *testing.T) {
		sort := NewSearchSort(false)
		if sort.Direction != "descending" {
			t.Errorf("Direction = %q, want 'descending'", sort.Direction)
		}
	})
}

func TestJSONSerialization(t *testing.T) {
	t.Run("RichText marshal", func(t *testing.T) {
		rt := NewRichText("Hello")
		data, err := json.Marshal(rt)
		if err != nil {
			t.Fatalf("Marshal error: %v", err)
		}

		var decoded RichText
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}

		if decoded.Type != "text" {
			t.Errorf("Type = %q, want 'text'", decoded.Type)
		}
		if decoded.Text == nil || decoded.Text.Content != "Hello" {
			t.Error("Text content not preserved")
		}
	})

	t.Run("Page unmarshal", func(t *testing.T) {
		pageJSON := `{
			"object": "page",
			"id": "page-123",
			"created_time": "2024-01-01T00:00:00.000Z",
			"last_edited_time": "2024-01-02T00:00:00.000Z",
			"archived": false,
			"url": "https://notion.so/page-123",
			"properties": {
				"Name": {
					"type": "title",
					"title": [{"plain_text": "Test Page"}]
				}
			},
			"parent": {
				"type": "workspace",
				"workspace": true
			}
		}`

		var page Page
		if err := json.Unmarshal([]byte(pageJSON), &page); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}

		if page.ID != "page-123" {
			t.Errorf("ID = %q, want 'page-123'", page.ID)
		}
		if page.Title() != "Test Page" {
			t.Errorf("Title() = %q, want 'Test Page'", page.Title())
		}
	})

	t.Run("Block unmarshal", func(t *testing.T) {
		blockJSON := `{
			"object": "block",
			"id": "block-123",
			"type": "paragraph",
			"has_children": false,
			"archived": false,
			"paragraph": {
				"rich_text": [{"type": "text", "plain_text": "Hello"}],
				"color": "default"
			}
		}`

		var block Block
		if err := json.Unmarshal([]byte(blockJSON), &block); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}

		if block.Type != "paragraph" {
			t.Errorf("Type = %q, want 'paragraph'", block.Type)
		}
		if block.Paragraph == nil {
			t.Fatal("Paragraph is nil")
		}
		if PlainText(block.Paragraph.RichText) != "Hello" {
			t.Errorf("Paragraph text = %q, want 'Hello'", PlainText(block.Paragraph.RichText))
		}
	})

	t.Run("Database unmarshal", func(t *testing.T) {
		dbJSON := `{
			"object": "database",
			"id": "db-123",
			"title": [{"plain_text": "My Database"}],
			"description": [{"plain_text": "A test database"}],
			"properties": {
				"Name": {
					"id": "title",
					"name": "Name",
					"type": "title"
				},
				"Status": {
					"id": "status",
					"name": "Status",
					"type": "select",
					"select": {
						"options": [
							{"name": "Todo", "color": "red"},
							{"name": "Done", "color": "green"}
						]
					}
				}
			}
		}`

		var db Database
		if err := json.Unmarshal([]byte(dbJSON), &db); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}

		if db.ID != "db-123" {
			t.Errorf("ID = %q, want 'db-123'", db.ID)
		}
		if db.GetTitle() != "My Database" {
			t.Errorf("GetTitle() = %q, want 'My Database'", db.GetTitle())
		}
		if len(db.Properties) != 2 {
			t.Errorf("len(Properties) = %d, want 2", len(db.Properties))
		}
	})

	t.Run("Filter marshal", func(t *testing.T) {
		contains := "test"
		filter := Filter{
			And: []Filter{
				{
					Property: "Status",
					Select:   &SelectFilter{Equals: &contains},
				},
				{
					Property: "Name",
					Title:    &TextFilter{Contains: &contains},
				},
			},
		}

		data, err := json.Marshal(filter)
		if err != nil {
			t.Fatalf("Marshal error: %v", err)
		}

		// Verify it produces valid JSON
		var decoded map[string]any
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}

		if _, ok := decoded["and"]; !ok {
			t.Error("Expected 'and' key in marshaled filter")
		}
	})
}

func TestUserModel(t *testing.T) {
	userJSON := `{
		"object": "user",
		"id": "user-123",
		"type": "person",
		"name": "John Doe",
		"avatar_url": "https://example.com/avatar.png",
		"person": {
			"email": "john@example.com"
		}
	}`

	var user User
	if err := json.Unmarshal([]byte(userJSON), &user); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if user.ID != "user-123" {
		t.Errorf("ID = %q, want 'user-123'", user.ID)
	}
	if user.Name != "John Doe" {
		t.Errorf("Name = %q, want 'John Doe'", user.Name)
	}
	if user.Type != "person" {
		t.Errorf("Type = %q, want 'person'", user.Type)
	}
	if user.Person == nil {
		t.Fatal("Person is nil")
	}
	if user.Person.Email != "john@example.com" {
		t.Errorf("Person.Email = %q, want 'john@example.com'", user.Person.Email)
	}
}
