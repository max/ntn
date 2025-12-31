package models

type User struct {
	Object    string  `json:"object"`
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`

	// For type "person"
	Person *PersonDetails `json:"person,omitempty"`

	// For type "bot"
	Bot *BotDetails `json:"bot,omitempty"`
}

type PersonDetails struct {
	Email string `json:"email"`
}

type BotDetails struct {
	Owner         Owner  `json:"owner"`
	WorkspaceName string `json:"workspace_name"`
}

type Owner struct {
	Type string `json:"type"`
	// If type is "user", this will be populated
	User *User `json:"user,omitempty"`
}

type UsersListResponse struct {
	Object     string `json:"object"`
	Results    []User `json:"results"`
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
}
