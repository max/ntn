package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mschoening/not/internal/models"
)

func TestClientHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Authorization header
		if auth := r.Header.Get("Authorization"); auth != "Bearer secret-token-123" {
			t.Errorf("Authorization = %q, want 'Bearer secret-token-123'", auth)
		}
		// Verify Notion-Version header
		if ver := r.Header.Get("Notion-Version"); ver != NotionVersion {
			t.Errorf("Notion-Version = %q, want %q", ver, NotionVersion)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"object": "user", "id": "123"})
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "secret-token-123",
		baseURL:    server.URL,
	}

	var result map[string]any
	err := client.do("GET", "", nil, &result)
	if err != nil {
		t.Fatalf("do() error: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	err := &APIError{
		Code:    "validation_error",
		Message: "Invalid property",
		Status:  400,
	}

	expected := "validation_error: Invalid property"
	if err.Error() != expected {
		t.Errorf("Error() = %q, want %q", err.Error(), expected)
	}
}

func TestNewClient(t *testing.T) {
	client := New("my-token")

	if client == nil {
		t.Fatal("New() returned nil")
	}
	if client.apiToken != "my-token" {
		t.Errorf("apiToken = %q, want 'my-token'", client.apiToken)
	}
	if client.httpClient == nil {
		t.Error("httpClient is nil")
	}
}

func TestMissingToken(t *testing.T) {
	client := New("")

	var result map[string]any
	err := client.do("GET", "/users", nil, &result)

	if err == nil {
		t.Fatal("Expected error for missing token, got nil")
	}
	if err != ErrMissingToken {
		t.Errorf("Expected ErrMissingToken, got: %v", err)
	}
}

// MockRoundTripper for testing HTTP requests
type MockRoundTripper struct {
	Response *http.Response
	Err      error
	Requests []*http.Request
}

func (m *MockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	m.Requests = append(m.Requests, req)
	return m.Response, m.Err
}

func TestClientDo(t *testing.T) {
	t.Run("successful request", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify headers
			if r.Header.Get("Authorization") != "Bearer test-token" {
				t.Errorf("Authorization header = %q", r.Header.Get("Authorization"))
			}
			if r.Header.Get("Notion-Version") != NotionVersion {
				t.Errorf("Notion-Version header = %q", r.Header.Get("Notion-Version"))
			}
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("Content-Type header = %q", r.Header.Get("Content-Type"))
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(models.User{
				Object: "user",
				ID:     "user-123",
				Name:   "Test User",
			})
		})

		server := httptest.NewServer(handler)
		defer server.Close()

		client := &Client{
			httpClient: server.Client(),
			apiToken:   "test-token",
			baseURL:    server.URL,
		}

		var user models.User
		err := client.do("GET", "", nil, &user)

		if err != nil {
			t.Fatalf("do() error: %v", err)
		}
		if user.ID != "user-123" {
			t.Errorf("user.ID = %q, want 'user-123'", user.ID)
		}
	})

	t.Run("API error response", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIError{
				Code:    "validation_error",
				Message: "Invalid request",
				Status:  400,
			})
		})

		server := httptest.NewServer(handler)
		defer server.Close()

		client := &Client{
			httpClient: server.Client(),
			apiToken:   "test-token",
			baseURL:    server.URL,
		}

		var result map[string]any
		err := client.do("GET", "", nil, &result)

		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		apiErr, ok := err.(*APIError)
		if !ok {
			t.Fatalf("Expected *APIError, got %T", err)
		}
		if apiErr.Code != "validation_error" {
			t.Errorf("Code = %q, want 'validation_error'", apiErr.Code)
		}
	})

	t.Run("request with body", func(t *testing.T) {
		var receivedBody map[string]any

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&receivedBody)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		})

		server := httptest.NewServer(handler)
		defer server.Close()

		client := &Client{
			httpClient: server.Client(),
			apiToken:   "test-token",
			baseURL:    server.URL,
		}

		body := map[string]string{"query": "test"}
		var result map[string]string
		err := client.do("POST", "", body, &result)

		if err != nil {
			t.Fatalf("do() error: %v", err)
		}
		if receivedBody["query"] != "test" {
			t.Errorf("receivedBody[query] = %v, want 'test'", receivedBody["query"])
		}
	})
}

func TestListUsers(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Method = %q, want GET", r.Method)
		}

		resp := models.UsersListResponse{
			Object: "list",
			Results: []models.User{
				{Object: "user", ID: "user-1", Name: "Alice", Type: "person"},
				{Object: "user", ID: "user-2", Name: "Bob", Type: "person"},
			},
			HasMore: false,
		}
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	var resp models.UsersListResponse
	err := client.do("GET", "/users", nil, &resp)

	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Errorf("len(Results) = %d, want 2", len(resp.Results))
	}
	if resp.Results[0].Name != "Alice" {
		t.Errorf("Results[0].Name = %q, want 'Alice'", resp.Results[0].Name)
	}
}

func TestSearch(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %q, want POST", r.Method)
		}

		var req models.SearchRequest
		json.NewDecoder(r.Body).Decode(&req)

		if req.Query != "test query" {
			t.Errorf("Query = %q, want 'test query'", req.Query)
		}

		// Return mock results
		resp := models.SearchResponse{
			Object:  "list",
			HasMore: false,
		}
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	req := &models.SearchRequest{
		Query:    "test query",
		PageSize: 10,
	}

	var resp models.SearchResponse
	err := client.do("POST", "/search", req, &resp)

	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
}

func TestGetPage(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := models.Page{
			Object: "page",
			ID:     "page-123",
			URL:    "https://notion.so/page-123",
			Properties: map[string]models.Property{
				"title": {
					Type:  "title",
					Title: []models.RichText{{PlainText: "Test Page"}},
				},
			},
		}
		json.NewEncoder(w).Encode(page)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	var page models.Page
	err := client.do("GET", "/pages/page-123", nil, &page)

	if err != nil {
		t.Fatalf("GetPage error: %v", err)
	}
	if page.ID != "page-123" {
		t.Errorf("ID = %q, want 'page-123'", page.ID)
	}
	if page.Title() != "Test Page" {
		t.Errorf("Title() = %q, want 'Test Page'", page.Title())
	}
}

func TestQueryDatabase(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %q, want POST", r.Method)
		}

		var req models.DatabaseQueryRequest
		json.NewDecoder(r.Body).Decode(&req)

		resp := models.DatabaseQueryResponse{
			Object: "list",
			Results: []models.Page{
				{Object: "page", ID: "row-1"},
				{Object: "page", ID: "row-2"},
			},
			HasMore: false,
		}
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	req := &models.DatabaseQueryRequest{
		PageSize: 100,
	}

	var resp models.DatabaseQueryResponse
	err := client.do("POST", "/databases/db-123/query", req, &resp)

	if err != nil {
		t.Fatalf("QueryDatabase error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Errorf("len(Results) = %d, want 2", len(resp.Results))
	}
}

func TestGetBlockChildren(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := models.BlocksListResponse{
			Object: "list",
			Results: []models.Block{
				{
					Object: "block",
					ID:     "block-1",
					Type:   "paragraph",
					Paragraph: &models.ParagraphBlock{
						RichText: []models.RichText{{PlainText: "Hello"}},
					},
				},
			},
			HasMore: false,
		}
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	var resp models.BlocksListResponse
	err := client.do("GET", "/blocks/block-123/children", nil, &resp)

	if err != nil {
		t.Fatalf("GetBlockChildren error: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Errorf("len(Results) = %d, want 1", len(resp.Results))
	}
	if resp.Results[0].Type != "paragraph" {
		t.Errorf("Type = %q, want 'paragraph'", resp.Results[0].Type)
	}
}

func TestAppendBlockChildren(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" {
			t.Errorf("Method = %q, want PATCH", r.Method)
		}

		var req models.BlockAppendRequest
		json.NewDecoder(r.Body).Decode(&req)

		if len(req.Children) != 1 {
			t.Errorf("len(Children) = %d, want 1", len(req.Children))
		}

		resp := models.BlocksListResponse{
			Object:  "list",
			Results: req.Children,
			HasMore: false,
		}
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	children := []models.Block{
		models.NewParagraphBlock("Test paragraph"),
	}

	req := models.BlockAppendRequest{Children: children}
	var resp models.BlocksListResponse
	err := client.do("PATCH", "/blocks/block-123/children", req, &resp)

	if err != nil {
		t.Fatalf("AppendBlockChildren error: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Errorf("len(Results) = %d, want 1", len(resp.Results))
	}
}

func TestDeleteBlock(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Method = %q, want DELETE", r.Method)
		}

		block := models.Block{
			Object:   "block",
			ID:       "block-123",
			Archived: true,
		}
		json.NewEncoder(w).Encode(block)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	var block models.Block
	err := client.do("DELETE", "/blocks/block-123", nil, &block)

	if err != nil {
		t.Fatalf("DeleteBlock error: %v", err)
	}
	if !block.Archived {
		t.Error("Archived = false, want true")
	}
}

func TestGetMe(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me" {
			t.Errorf("Path = %q, want '/users/me'", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("Method = %q, want GET", r.Method)
		}

		user := models.User{
			Object: "user",
			ID:     "user-me",
			Name:   "Current User",
			Type:   "person",
		}
		json.NewEncoder(w).Encode(user)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	user, err := client.GetMe()
	if err != nil {
		t.Fatalf("GetMe error: %v", err)
	}
	if user.ID != "user-me" {
		t.Errorf("ID = %q, want 'user-me'", user.ID)
	}
	if user.Name != "Current User" {
		t.Errorf("Name = %q, want 'Current User'", user.Name)
	}
}

func TestGetUser(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/user-123" {
			t.Errorf("Path = %q, want '/users/user-123'", r.URL.Path)
		}

		user := models.User{
			Object: "user",
			ID:     "user-123",
			Name:   "Test User",
		}
		json.NewEncoder(w).Encode(user)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	user, err := client.GetUser("user-123")
	if err != nil {
		t.Fatalf("GetUser error: %v", err)
	}
	if user.ID != "user-123" {
		t.Errorf("ID = %q, want 'user-123'", user.ID)
	}
}

func TestCreatePage(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pages" {
			t.Errorf("Path = %q, want '/pages'", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Method = %q, want POST", r.Method)
		}

		var req models.PageCreateRequest
		json.NewDecoder(r.Body).Decode(&req)

		page := models.Page{
			Object: "page",
			ID:     "new-page-id",
			URL:    "https://notion.so/new-page-id",
		}
		json.NewEncoder(w).Encode(page)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	req := &models.PageCreateRequest{
		Parent: models.NewPageParent("parent-id"),
		Properties: map[string]models.Property{
			"title": models.NewTitleProperty("Test Page"),
		},
	}

	page, err := client.CreatePage(req)
	if err != nil {
		t.Fatalf("CreatePage error: %v", err)
	}
	if page.ID != "new-page-id" {
		t.Errorf("ID = %q, want 'new-page-id'", page.ID)
	}
}

func TestGetDatabase(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/databases/db-123" {
			t.Errorf("Path = %q, want '/databases/db-123'", r.URL.Path)
		}

		db := models.Database{
			Object: "database",
			ID:     "db-123",
			Title:  []models.RichText{{PlainText: "Test DB"}},
		}
		json.NewEncoder(w).Encode(db)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	db, err := client.GetDatabase("db-123")
	if err != nil {
		t.Fatalf("GetDatabase error: %v", err)
	}
	if db.ID != "db-123" {
		t.Errorf("ID = %q, want 'db-123'", db.ID)
	}
	if db.GetTitle() != "Test DB" {
		t.Errorf("Title = %q, want 'Test DB'", db.GetTitle())
	}
}

func TestGetBlock(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/blocks/block-123" {
			t.Errorf("Path = %q, want '/blocks/block-123'", r.URL.Path)
		}

		block := models.Block{
			Object: "block",
			ID:     "block-123",
			Type:   "paragraph",
			Paragraph: &models.ParagraphBlock{
				RichText: []models.RichText{{PlainText: "Hello"}},
			},
		}
		json.NewEncoder(w).Encode(block)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	block, err := client.GetBlock("block-123")
	if err != nil {
		t.Fatalf("GetBlock error: %v", err)
	}
	if block.ID != "block-123" {
		t.Errorf("ID = %q, want 'block-123'", block.ID)
	}
	if block.Type != "paragraph" {
		t.Errorf("Type = %q, want 'paragraph'", block.Type)
	}
}

func TestArchivePage(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" {
			t.Errorf("Method = %q, want PATCH", r.Method)
		}

		var req models.PageUpdateRequest
		json.NewDecoder(r.Body).Decode(&req)

		if req.Archived == nil || !*req.Archived {
			t.Error("Expected archived=true in request")
		}

		page := models.Page{
			Object:   "page",
			ID:       "page-123",
			Archived: true,
		}
		json.NewEncoder(w).Encode(page)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		apiToken:   "test-token",
		baseURL:    server.URL,
	}

	page, err := client.ArchivePage("page-123")
	if err != nil {
		t.Fatalf("ArchivePage error: %v", err)
	}
	if !page.Archived {
		t.Error("Expected page to be archived")
	}
}

func TestGetBlockChildrenPagination(t *testing.T) {
	t.Run("with page_size", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify the page_size query param is correctly formatted
			pageSize := r.URL.Query().Get("page_size")
			if pageSize != "100" {
				t.Errorf("page_size = %q, want '100'", pageSize)
			}

			resp := models.BlocksListResponse{
				Object:  "list",
				Results: []models.Block{},
				HasMore: false,
			}
			json.NewEncoder(w).Encode(resp)
		})

		server := httptest.NewServer(handler)
		defer server.Close()

		client := &Client{
			httpClient: server.Client(),
			apiToken:   "test-token",
			baseURL:    server.URL,
		}

		_, err := client.GetBlockChildren("block-123", "", 100)
		if err != nil {
			t.Fatalf("GetBlockChildren error: %v", err)
		}
	})

	t.Run("with cursor and page_size", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cursor := r.URL.Query().Get("start_cursor")
			pageSize := r.URL.Query().Get("page_size")

			if cursor != "abc123" {
				t.Errorf("start_cursor = %q, want 'abc123'", cursor)
			}
			if pageSize != "50" {
				t.Errorf("page_size = %q, want '50'", pageSize)
			}

			resp := models.BlocksListResponse{
				Object:  "list",
				Results: []models.Block{},
				HasMore: false,
			}
			json.NewEncoder(w).Encode(resp)
		})

		server := httptest.NewServer(handler)
		defer server.Close()

		client := &Client{
			httpClient: server.Client(),
			apiToken:   "test-token",
			baseURL:    server.URL,
		}

		_, err := client.GetBlockChildren("block-123", "abc123", 50)
		if err != nil {
			t.Fatalf("GetBlockChildren error: %v", err)
		}
	})
}
