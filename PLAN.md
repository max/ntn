# ntn - Notion CLI Implementation Plan

Based on Notion API v2022-06-28 documentation.

## API Endpoints Reference

### Users
| Method | Path | CLI Command |
|--------|------|-------------|
| GET | `/v1/users` | `ntn users list` |
| GET | `/v1/users/{user_id}` | `ntn users get <id>` |
| GET | `/v1/users/me` | `ntn users me` |

### Search
| Method | Path | CLI Command |
|--------|------|-------------|
| POST | `/v1/search` | `ntn search <query>` |

### Pages
| Method | Path | CLI Command |
|--------|------|-------------|
| POST | `/v1/pages` | `ntn pages create` |
| GET | `/v1/pages/{page_id}` | `ntn pages get <id>` |
| PATCH | `/v1/pages/{page_id}` | `ntn pages update <id>` |
| PUT | `/v1/pages/{page_id}` | `ntn pages archive <id>` |
| GET | `/v1/pages/{page_id}/properties/{property_id}` | `ntn pages prop <page_id> <prop_id>` |

### Databases
| Method | Path | CLI Command |
|--------|------|-------------|
| GET | `/v1/databases/{database_id}` | `ntn db get <id>` |
| POST | `/v1/databases/{database_id}/query` | `ntn db query <id>` |
| POST | `/v1/databases` | `ntn db create` |
| PATCH | `/v1/databases/{database_id}` | `ntn db update <id>` |

### Blocks
| Method | Path | CLI Command |
|--------|------|-------------|
| GET | `/v1/blocks/{block_id}` | `ntn blocks get <id>` |
| GET | `/v1/blocks/{block_id}/children` | `ntn blocks children <id>` |
| PATCH | `/v1/blocks/{block_id}/children` | `ntn blocks append <id>` |
| PATCH | `/v1/blocks/{block_id}` | `ntn blocks update <id>` |
| DELETE | `/v1/blocks/{block_id}` | `ntn blocks delete <id>` |

### Comments
| Method | Path | CLI Command |
|--------|------|-------------|
| GET | `/v1/comments` | `ntn comments list --block-id <id>` |
| GET | `/v1/comments/{comment_id}` | `ntn comments get <id>` |
| POST | `/v1/comments` | `ntn comments create` |

---

## Models to Implement

### Rich Text Object
```go
type RichText struct {
    Type        string       `json:"type"` // text, mention, equation
    Text        *TextObject  `json:"text,omitempty"`
    Mention     *Mention     `json:"mention,omitempty"`
    Equation    *Equation    `json:"equation,omitempty"`
    Annotations *Annotations `json:"annotations,omitempty"`
    PlainText   string       `json:"plain_text"`
    Href        *string      `json:"href,omitempty"`
}

type TextObject struct {
    Content string `json:"content"`
    Link    *Link  `json:"link,omitempty"`
}

type Link struct {
    URL string `json:"url"`
}

type Annotations struct {
    Bold          bool   `json:"bold"`
    Italic        bool   `json:"italic"`
    Strikethrough bool   `json:"strikethrough"`
    Underline     bool   `json:"underline"`
    Code          bool   `json:"code"`
    Color         string `json:"color"`
}
```

### Property Values (for pages/database rows)
```go
// Property types: title, rich_text, number, select, multi_select,
// date, people, files, checkbox, url, email, phone_number,
// formula, relation, rollup, created_time, created_by,
// last_edited_time, last_edited_by, status, unique_id

type Property struct {
    ID          string       `json:"id"`
    Type        string       `json:"type"`
    Title       []RichText   `json:"title,omitempty"`
    RichText    []RichText   `json:"rich_text,omitempty"`
    Number      *float64     `json:"number,omitempty"`
    Select      *SelectOption `json:"select,omitempty"`
    MultiSelect []SelectOption `json:"multi_select,omitempty"`
    Date        *DateProperty `json:"date,omitempty"`
    People      []User       `json:"people,omitempty"`
    Files       []File       `json:"files,omitempty"`
    Checkbox    *bool        `json:"checkbox,omitempty"`
    URL         *string      `json:"url,omitempty"`
    Email       *string      `json:"email,omitempty"`
    PhoneNumber *string      `json:"phone_number,omitempty"`
    Relation    []Relation   `json:"relation,omitempty"`
    // Read-only
    Formula     *Formula     `json:"formula,omitempty"`
    Rollup      *Rollup      `json:"rollup,omitempty"`
    CreatedTime *string      `json:"created_time,omitempty"`
    CreatedBy   *User        `json:"created_by,omitempty"`
    LastEditedTime *string   `json:"last_edited_time,omitempty"`
    LastEditedBy   *User     `json:"last_edited_by,omitempty"`
    Status      *Status      `json:"status,omitempty"`
    UniqueID    *UniqueID    `json:"unique_id,omitempty"`
}

type SelectOption struct {
    ID    string `json:"id,omitempty"`
    Name  string `json:"name"`
    Color string `json:"color,omitempty"`
}

type DateProperty struct {
    Start    string  `json:"start"`
    End      *string `json:"end,omitempty"`
    TimeZone *string `json:"time_zone,omitempty"`
}
```

### Block Types
```go
// Block types: paragraph, heading_1, heading_2, heading_3,
// bulleted_list_item, numbered_list_item, to_do, toggle,
// code, quote, callout, divider, table_of_contents, breadcrumb,
// column_list, column, child_page, child_database, embed,
// image, video, audio, file, pdf, bookmark, link_preview,
// synced_block, template, table, table_row

type Block struct {
    Object         string `json:"object"` // "block"
    ID             string `json:"id"`
    Parent         Parent `json:"parent"`
    Type           string `json:"type"`
    CreatedTime    string `json:"created_time"`
    LastEditedTime string `json:"last_edited_time"`
    CreatedBy      User   `json:"created_by"`
    LastEditedBy   User   `json:"last_edited_by"`
    HasChildren    bool   `json:"has_children"`
    Archived       bool   `json:"archived"`

    // Type-specific content (only one populated based on Type)
    Paragraph        *ParagraphBlock        `json:"paragraph,omitempty"`
    Heading1         *HeadingBlock          `json:"heading_1,omitempty"`
    Heading2         *HeadingBlock          `json:"heading_2,omitempty"`
    Heading3         *HeadingBlock          `json:"heading_3,omitempty"`
    BulletedListItem *ListItemBlock         `json:"bulleted_list_item,omitempty"`
    NumberedListItem *ListItemBlock         `json:"numbered_list_item,omitempty"`
    ToDo             *ToDoBlock             `json:"to_do,omitempty"`
    Toggle           *ToggleBlock           `json:"toggle,omitempty"`
    Code             *CodeBlock             `json:"code,omitempty"`
    Quote            *QuoteBlock            `json:"quote,omitempty"`
    Callout          *CalloutBlock          `json:"callout,omitempty"`
    Divider          *struct{}              `json:"divider,omitempty"`
    Image            *FileBlock             `json:"image,omitempty"`
    Video            *FileBlock             `json:"video,omitempty"`
    File             *FileBlock             `json:"file,omitempty"`
    PDF              *FileBlock             `json:"pdf,omitempty"`
    Bookmark         *BookmarkBlock         `json:"bookmark,omitempty"`
    ChildPage        *ChildPageBlock        `json:"child_page,omitempty"`
    ChildDatabase    *ChildDatabaseBlock    `json:"child_database,omitempty"`
    Table            *TableBlock            `json:"table,omitempty"`
    TableRow         *TableRowBlock         `json:"table_row,omitempty"`
}

type ParagraphBlock struct {
    RichText []RichText `json:"rich_text"`
    Color    string     `json:"color,omitempty"`
    Children []Block    `json:"children,omitempty"`
}

type HeadingBlock struct {
    RichText     []RichText `json:"rich_text"`
    Color        string     `json:"color,omitempty"`
    IsToggleable bool       `json:"is_toggleable"`
}

type ToDoBlock struct {
    RichText []RichText `json:"rich_text"`
    Checked  bool       `json:"checked"`
    Color    string     `json:"color,omitempty"`
    Children []Block    `json:"children,omitempty"`
}

type CodeBlock struct {
    RichText []RichText `json:"rich_text"`
    Caption  []RichText `json:"caption"`
    Language string     `json:"language"`
}
```

### Page Object
```go
type Page struct {
    Object         string              `json:"object"` // "page"
    ID             string              `json:"id"`
    CreatedTime    string              `json:"created_time"`
    LastEditedTime string              `json:"last_edited_time"`
    CreatedBy      User                `json:"created_by"`
    LastEditedBy   User                `json:"last_edited_by"`
    Archived       bool                `json:"archived"`
    Icon           *Icon               `json:"icon,omitempty"`
    Cover          *File               `json:"cover,omitempty"`
    Properties     map[string]Property `json:"properties"`
    Parent         Parent              `json:"parent"`
    URL            string              `json:"url"`
}

type Parent struct {
    Type       string  `json:"type"` // database_id, page_id, workspace
    DatabaseID *string `json:"database_id,omitempty"`
    PageID     *string `json:"page_id,omitempty"`
    Workspace  bool    `json:"workspace,omitempty"`
}
```

### Database Object
```go
type Database struct {
    Object         string                      `json:"object"` // "database"
    ID             string                      `json:"id"`
    CreatedTime    string                      `json:"created_time"`
    LastEditedTime string                      `json:"last_edited_time"`
    Title          []RichText                  `json:"title"`
    Description    []RichText                  `json:"description"`
    Icon           *Icon                       `json:"icon,omitempty"`
    Cover          *File                       `json:"cover,omitempty"`
    Properties     map[string]DatabaseProperty `json:"properties"`
    Parent         Parent                      `json:"parent"`
    URL            string                      `json:"url"`
    Archived       bool                        `json:"archived"`
    IsInline       bool                        `json:"is_inline"`
}

type DatabaseProperty struct {
    ID          string        `json:"id"`
    Name        string        `json:"name"`
    Type        string        `json:"type"`
    // Type-specific config
    Select      *SelectConfig      `json:"select,omitempty"`
    MultiSelect *SelectConfig      `json:"multi_select,omitempty"`
    Number      *NumberConfig      `json:"number,omitempty"`
    Formula     *FormulaConfig     `json:"formula,omitempty"`
    Relation    *RelationConfig    `json:"relation,omitempty"`
    Rollup      *RollupConfig      `json:"rollup,omitempty"`
    Status      *StatusConfig      `json:"status,omitempty"`
}
```

### Search/Query Objects
```go
type SearchRequest struct {
    Query       string       `json:"query,omitempty"`
    Filter      *SearchFilter `json:"filter,omitempty"`
    Sort        *SearchSort  `json:"sort,omitempty"`
    StartCursor string       `json:"start_cursor,omitempty"`
    PageSize    int          `json:"page_size,omitempty"`
}

type SearchFilter struct {
    Value    string `json:"value"`    // "page" or "database"
    Property string `json:"property"` // "object"
}

type DatabaseQueryRequest struct {
    Filter      *Filter      `json:"filter,omitempty"`
    Sorts       []Sort       `json:"sorts,omitempty"`
    StartCursor string       `json:"start_cursor,omitempty"`
    PageSize    int          `json:"page_size,omitempty"`
}

// Filter supports compound (and/or) and property filters
type Filter struct {
    And      []Filter         `json:"and,omitempty"`
    Or       []Filter         `json:"or,omitempty"`
    Property string           `json:"property,omitempty"`
    // Property type filters
    Checkbox *CheckboxFilter  `json:"checkbox,omitempty"`
    Date     *DateFilter      `json:"date,omitempty"`
    Number   *NumberFilter    `json:"number,omitempty"`
    RichText *TextFilter      `json:"rich_text,omitempty"`
    Select   *SelectFilter    `json:"select,omitempty"`
    // ... other property type filters
}
```

---

## Implementation Phases

### Phase 1: Foundation ✅
- [x] Project scaffold with Cobra + Viper
- [x] Config commands (init, get, set)
- [x] HTTP client with auth
- [x] User model
- [x] `users list/get/me` commands

### Phase 2: Core Models
- [ ] Rich text model (`internal/models/richtext.go`)
- [ ] Property model (`internal/models/property.go`)
- [ ] Parent model (`internal/models/parent.go`)
- [ ] Pagination helpers (`internal/models/pagination.go`)

### Phase 3: Search & Read
- [ ] Search model + client method
- [ ] `search` command with `--filter` flag
- [ ] Page model
- [ ] `pages get` command
- [ ] Database model
- [ ] `db get` command
- [ ] `db list` command (via search filter)
- [ ] `db query` command with `--filter` and `--sort`

### Phase 4: Block Reading
- [ ] Block model (all types)
- [ ] `blocks get` command
- [ ] `blocks children` command with `--recursive` flag
- [ ] Markdown output formatter for blocks

### Phase 5: Write Operations
- [ ] `pages create` command
- [ ] `pages update` command
- [ ] `pages archive` command
- [ ] `db add` command (add row to database)
- [ ] `blocks append` command
- [ ] `blocks delete` command

### Phase 6: Advanced Features
- [ ] Comments commands
- [ ] Interactive mode for complex inputs
- [ ] Watch mode for live updates
- [ ] Export to markdown
- [ ] Template support

---

## CLI Flags Reference

### Global Flags
```
--config string   Config file (default ~/.ntn.yaml)
--json            Output as JSON
--quiet           Suppress non-essential output
```

### Search Flags
```
ntn search <query>
  --filter string   Filter by type: page, database
  --sort string     Sort: last_edited_time (default), created_time
  --limit int       Max results (default 100)
```

### Database Query Flags
```
ntn db query <id>
  --filter string   JSON filter object
  --sort string     Property to sort by
  --order string    asc or desc (default desc)
  --limit int       Max results (default 100)
```

### Block Commands
```
ntn blocks children <id>
  --recursive       Fetch all nested children
  --markdown        Output as markdown
```

---

## File Structure

```
ntn/
├── cmd/
│   ├── root.go
│   ├── config.go      ✅
│   ├── users.go       ✅
│   ├── search.go
│   ├── pages.go
│   ├── db.go
│   ├── blocks.go
│   └── comments.go
├── internal/
│   ├── client/
│   │   ├── client.go  ✅
│   │   ├── users.go   ✅
│   │   ├── search.go
│   │   ├── pages.go
│   │   ├── databases.go
│   │   ├── blocks.go
│   │   └── comments.go
│   ├── models/
│   │   ├── user.go    ✅
│   │   ├── richtext.go
│   │   ├── property.go
│   │   ├── page.go
│   │   ├── database.go
│   │   ├── block.go
│   │   ├── search.go
│   │   ├── comment.go
│   │   └── pagination.go
│   └── output/
│       ├── table.go
│       ├── json.go
│       └── markdown.go
├── main.go
├── go.mod
└── PLAN.md
```
