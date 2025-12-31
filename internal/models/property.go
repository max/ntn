package models

// Property represents a page property value
type Property struct {
	ID             string         `json:"id,omitempty"`
	Type           string         `json:"type"`
	Title          []RichText     `json:"title,omitempty"`
	RichText       []RichText     `json:"rich_text,omitempty"`
	Number         *float64       `json:"number,omitempty"`
	Select         *SelectOption  `json:"select,omitempty"`
	MultiSelect    []SelectOption `json:"multi_select,omitempty"`
	Status         *SelectOption  `json:"status,omitempty"`
	Date           *DateValue     `json:"date,omitempty"`
	People         []User         `json:"people,omitempty"`
	Files          []File         `json:"files,omitempty"`
	Checkbox       *bool          `json:"checkbox,omitempty"`
	URL            *string        `json:"url,omitempty"`
	Email          *string        `json:"email,omitempty"`
	PhoneNumber    *string        `json:"phone_number,omitempty"`
	Relation       []IDRef        `json:"relation,omitempty"`
	Formula        *FormulaValue  `json:"formula,omitempty"`
	Rollup         *RollupValue   `json:"rollup,omitempty"`
	CreatedTime    *string        `json:"created_time,omitempty"`
	CreatedBy      *User          `json:"created_by,omitempty"`
	LastEditedTime *string        `json:"last_edited_time,omitempty"`
	LastEditedBy   *User          `json:"last_edited_by,omitempty"`
	UniqueID       *UniqueID      `json:"unique_id,omitempty"`
}

// SelectOption represents a select or multi-select option
type SelectOption struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// DateValue represents a date or date range
type DateValue struct {
	Start    string  `json:"start"`
	End      *string `json:"end,omitempty"`
	TimeZone *string `json:"time_zone,omitempty"`
}

// FormulaValue represents a computed formula result
type FormulaValue struct {
	Type    string     `json:"type"` // string, number, boolean, date
	String  *string    `json:"string,omitempty"`
	Number  *float64   `json:"number,omitempty"`
	Boolean *bool      `json:"boolean,omitempty"`
	Date    *DateValue `json:"date,omitempty"`
}

// RollupValue represents a rollup computation result
type RollupValue struct {
	Type   string     `json:"type"` // number, date, array
	Number *float64   `json:"number,omitempty"`
	Date   *DateValue `json:"date,omitempty"`
	Array  []Property `json:"array,omitempty"`
}

// UniqueID represents an auto-generated unique ID
type UniqueID struct {
	Prefix *string `json:"prefix,omitempty"`
	Number int     `json:"number"`
}

// DatabaseProperty represents a property schema in a database
type DatabaseProperty struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Type           string          `json:"type"`
	Title          *struct{}       `json:"title,omitempty"`
	RichText       *struct{}       `json:"rich_text,omitempty"`
	Number         *NumberConfig   `json:"number,omitempty"`
	Select         *SelectConfig   `json:"select,omitempty"`
	MultiSelect    *SelectConfig   `json:"multi_select,omitempty"`
	Status         *StatusConfig   `json:"status,omitempty"`
	Date           *struct{}       `json:"date,omitempty"`
	People         *struct{}       `json:"people,omitempty"`
	Files          *struct{}       `json:"files,omitempty"`
	Checkbox       *struct{}       `json:"checkbox,omitempty"`
	URL            *struct{}       `json:"url,omitempty"`
	Email          *struct{}       `json:"email,omitempty"`
	PhoneNumber    *struct{}       `json:"phone_number,omitempty"`
	Formula        *FormulaConfig  `json:"formula,omitempty"`
	Relation       *RelationConfig `json:"relation,omitempty"`
	Rollup         *RollupConfig   `json:"rollup,omitempty"`
	CreatedTime    *struct{}       `json:"created_time,omitempty"`
	CreatedBy      *struct{}       `json:"created_by,omitempty"`
	LastEditedTime *struct{}       `json:"last_edited_time,omitempty"`
	LastEditedBy   *struct{}       `json:"last_edited_by,omitempty"`
}

// NumberConfig defines number property configuration
type NumberConfig struct {
	Format string `json:"format"` // number, number_with_commas, percent, dollar, etc.
}

// SelectConfig defines select/multi-select property configuration
type SelectConfig struct {
	Options []SelectOption `json:"options"`
}

// StatusConfig defines status property configuration
type StatusConfig struct {
	Options []SelectOption `json:"options"`
	Groups  []StatusGroup  `json:"groups"`
}

// StatusGroup groups status options
type StatusGroup struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Color     string   `json:"color"`
	OptionIDs []string `json:"option_ids"`
}

// FormulaConfig defines formula property configuration
type FormulaConfig struct {
	Expression string `json:"expression"`
}

// RelationConfig defines relation property configuration
type RelationConfig struct {
	DatabaseID     string              `json:"database_id"`
	Type           string              `json:"type"` // single_property, dual_property
	SingleProperty *struct{}           `json:"single_property,omitempty"`
	DualProperty   *DualPropertyConfig `json:"dual_property,omitempty"`
}

// DualPropertyConfig defines dual property relation configuration
type DualPropertyConfig struct {
	SyncedPropertyName string `json:"synced_property_name"`
	SyncedPropertyID   string `json:"synced_property_id"`
}

// RollupConfig defines rollup property configuration
type RollupConfig struct {
	RelationPropertyName string `json:"relation_property_name"`
	RelationPropertyID   string `json:"relation_property_id"`
	RollupPropertyName   string `json:"rollup_property_name"`
	RollupPropertyID     string `json:"rollup_property_id"`
	Function             string `json:"function"`
}

// Helper functions for creating property values

// NewTitleProperty creates a title property value
func NewTitleProperty(text string) Property {
	return Property{
		Type:  "title",
		Title: NewRichTextSlice(text),
	}
}

// NewRichTextProperty creates a rich_text property value
func NewRichTextProperty(text string) Property {
	return Property{
		Type:     "rich_text",
		RichText: NewRichTextSlice(text),
	}
}

// NewNumberProperty creates a number property value
func NewNumberProperty(n float64) Property {
	return Property{
		Type:   "number",
		Number: &n,
	}
}

// NewCheckboxProperty creates a checkbox property value
func NewCheckboxProperty(checked bool) Property {
	return Property{
		Type:     "checkbox",
		Checkbox: &checked,
	}
}

// NewSelectProperty creates a select property value
func NewSelectProperty(name string) Property {
	return Property{
		Type:   "select",
		Select: &SelectOption{Name: name},
	}
}

// NewMultiSelectProperty creates a multi_select property value
func NewMultiSelectProperty(names ...string) Property {
	options := make([]SelectOption, len(names))
	for i, name := range names {
		options[i] = SelectOption{Name: name}
	}
	return Property{
		Type:        "multi_select",
		MultiSelect: options,
	}
}

// NewDateProperty creates a date property value
func NewDateProperty(start string, end *string) Property {
	return Property{
		Type: "date",
		Date: &DateValue{Start: start, End: end},
	}
}

// NewURLProperty creates a URL property value
func NewURLProperty(url string) Property {
	return Property{
		Type: "url",
		URL:  &url,
	}
}

// NewEmailProperty creates an email property value
func NewEmailProperty(email string) Property {
	return Property{
		Type:  "email",
		Email: &email,
	}
}

// NewRelationProperty creates a relation property value
func NewRelationProperty(pageIDs ...string) Property {
	refs := make([]IDRef, len(pageIDs))
	for i, id := range pageIDs {
		refs[i] = IDRef{ID: id}
	}
	return Property{
		Type:     "relation",
		Relation: refs,
	}
}
