//go:build integration
// +build integration

package client

import (
	"os"
	"testing"

	"github.com/mschoening/ntn/internal/models"
)

// Integration tests require:
// - NTN_API_TOKEN environment variable set
// - NTN_TEST_PAGE_ID for page tests (optional)
// - NTN_TEST_DATABASE_ID for database tests (optional)
//
// Run with: go test -tags=integration -v ./internal/client/

func getTestClient(t *testing.T) *Client {
	token := os.Getenv("NTN_API_TOKEN")
	if token == "" {
		t.Skip("NTN_API_TOKEN not set, skipping integration test")
	}
	return New(token)
}

func TestIntegration_GetMe(t *testing.T) {
	client := getTestClient(t)

	user, err := client.GetMe()
	if err != nil {
		t.Fatalf("GetMe() error: %v", err)
	}

	if user.Object != "user" {
		t.Errorf("Object = %q, want 'user'", user.Object)
	}
	if user.ID == "" {
		t.Error("ID is empty")
	}
	if user.Type != "bot" {
		t.Errorf("Type = %q, want 'bot'", user.Type)
	}

	t.Logf("Bot user: %s (ID: %s)", user.Name, user.ID)
}

func TestIntegration_ListUsers(t *testing.T) {
	client := getTestClient(t)

	resp, err := client.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers() error: %v", err)
	}

	if resp.Object != "list" {
		t.Errorf("Object = %q, want 'list'", resp.Object)
	}

	t.Logf("Found %d users", len(resp.Results))
	for _, user := range resp.Results {
		t.Logf("  - %s (%s)", user.Name, user.Type)
	}
}

func TestIntegration_Search(t *testing.T) {
	client := getTestClient(t)

	// Search for all pages
	req := &models.SearchRequest{
		Filter:   models.NewPageFilter(),
		PageSize: 5,
	}

	resp, err := client.Search(req)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}

	if resp.Object != "list" {
		t.Errorf("Object = %q, want 'list'", resp.Object)
	}

	t.Logf("Found %d pages (has_more: %t)", len(resp.Results), resp.HasMore)
}

func TestIntegration_SearchDatabases(t *testing.T) {
	client := getTestClient(t)

	resp, err := client.SearchDatabases("", 10)
	if err != nil {
		t.Fatalf("SearchDatabases() error: %v", err)
	}

	t.Logf("Found %d databases", len(resp.Results))
}

func TestIntegration_GetPage(t *testing.T) {
	client := getTestClient(t)

	pageID := os.Getenv("NTN_TEST_PAGE_ID")
	if pageID == "" {
		t.Skip("NTN_TEST_PAGE_ID not set")
	}

	page, err := client.GetPage(pageID)
	if err != nil {
		t.Fatalf("GetPage() error: %v", err)
	}

	if page.Object != "page" {
		t.Errorf("Object = %q, want 'page'", page.Object)
	}
	if page.ID == "" {
		t.Error("ID is empty")
	}

	t.Logf("Page: %s", page.Title())
	t.Logf("URL: %s", page.URL)
	t.Logf("Properties: %d", len(page.Properties))
}

func TestIntegration_GetBlockChildren(t *testing.T) {
	client := getTestClient(t)

	pageID := os.Getenv("NTN_TEST_PAGE_ID")
	if pageID == "" {
		t.Skip("NTN_TEST_PAGE_ID not set")
	}

	blocks, err := client.GetBlockChildrenAll(pageID)
	if err != nil {
		t.Fatalf("GetBlockChildrenAll() error: %v", err)
	}

	t.Logf("Found %d blocks", len(blocks))
	for i, block := range blocks {
		if i >= 5 {
			t.Logf("  ... and %d more", len(blocks)-5)
			break
		}
		t.Logf("  - [%s] %s", block.Type, block.ID[:8])
	}
}

func TestIntegration_GetDatabase(t *testing.T) {
	client := getTestClient(t)

	dbID := os.Getenv("NTN_TEST_DATABASE_ID")
	if dbID == "" {
		t.Skip("NTN_TEST_DATABASE_ID not set")
	}

	db, err := client.GetDatabase(dbID)
	if err != nil {
		t.Fatalf("GetDatabase() error: %v", err)
	}

	if db.Object != "database" {
		t.Errorf("Object = %q, want 'database'", db.Object)
	}

	t.Logf("Database: %s", db.GetTitle())
	t.Logf("Properties:")
	for name, prop := range db.Properties {
		t.Logf("  - %s (%s)", name, prop.Type)
	}
}

func TestIntegration_QueryDatabase(t *testing.T) {
	client := getTestClient(t)

	dbID := os.Getenv("NTN_TEST_DATABASE_ID")
	if dbID == "" {
		t.Skip("NTN_TEST_DATABASE_ID not set")
	}

	req := &models.DatabaseQueryRequest{
		PageSize: 5,
	}

	resp, err := client.QueryDatabase(dbID, req)
	if err != nil {
		t.Fatalf("QueryDatabase() error: %v", err)
	}

	t.Logf("Found %d rows (has_more: %t)", len(resp.Results), resp.HasMore)
	for i, page := range resp.Results {
		if i >= 3 {
			break
		}
		t.Logf("  - %s", page.Title())
	}
}

func TestIntegration_CreateAndDeletePage(t *testing.T) {
	client := getTestClient(t)

	parentPageID := os.Getenv("NTN_TEST_PAGE_ID")
	if parentPageID == "" {
		t.Skip("NTN_TEST_PAGE_ID not set")
	}

	// Create a test page
	createReq := &models.PageCreateRequest{
		Parent: models.NewPageParent(parentPageID),
		Properties: map[string]models.Property{
			"title": models.NewTitleProperty("Test Page (can delete)"),
		},
		Children: []models.Block{
			models.NewParagraphBlock("This is a test page created by integration tests."),
			models.NewHeading2Block("Test Heading"),
			models.NewBulletedListItemBlock("Item 1"),
			models.NewBulletedListItemBlock("Item 2"),
		},
	}

	page, err := client.CreatePage(createReq)
	if err != nil {
		t.Fatalf("CreatePage() error: %v", err)
	}

	t.Logf("Created page: %s", page.ID)
	t.Logf("URL: %s", page.URL)

	// Verify the page was created
	fetched, err := client.GetPage(page.ID)
	if err != nil {
		t.Fatalf("GetPage() error: %v", err)
	}
	if fetched.Title() != "Test Page (can delete)" {
		t.Errorf("Title = %q, want 'Test Page (can delete)'", fetched.Title())
	}

	// Archive the page (cleanup)
	archived, err := client.ArchivePage(page.ID)
	if err != nil {
		t.Fatalf("ArchivePage() error: %v", err)
	}
	if !archived.Archived {
		t.Error("Page was not archived")
	}

	t.Logf("Archived page: %s", archived.ID)
}

func TestIntegration_AppendBlocks(t *testing.T) {
	client := getTestClient(t)

	parentPageID := os.Getenv("NTN_TEST_PAGE_ID")
	if parentPageID == "" {
		t.Skip("NTN_TEST_PAGE_ID not set")
	}

	// First create a test page to append to
	createReq := &models.PageCreateRequest{
		Parent: models.NewPageParent(parentPageID),
		Properties: map[string]models.Property{
			"title": models.NewTitleProperty("Block Append Test (can delete)"),
		},
	}

	page, err := client.CreatePage(createReq)
	if err != nil {
		t.Fatalf("CreatePage() error: %v", err)
	}

	t.Logf("Created test page: %s", page.ID)

	// Append some blocks
	blocks := []models.Block{
		models.NewParagraphBlock("First paragraph"),
		models.NewHeading1Block("Main Heading"),
		models.NewToDoBlock("Task 1", false),
		models.NewToDoBlock("Task 2", true),
		models.NewCodeBlock("fmt.Println(\"Hello\")", "go"),
		models.NewDividerBlock(),
		models.NewQuoteBlock("This is a quote"),
	}

	resp, err := client.AppendBlockChildren(page.ID, blocks)
	if err != nil {
		t.Fatalf("AppendBlockChildren() error: %v", err)
	}

	t.Logf("Appended %d blocks", len(resp.Results))

	// Verify blocks were added
	children, err := client.GetBlockChildrenAll(page.ID)
	if err != nil {
		t.Fatalf("GetBlockChildrenAll() error: %v", err)
	}

	if len(children) != len(blocks) {
		t.Errorf("len(children) = %d, want %d", len(children), len(blocks))
	}

	// Cleanup
	client.ArchivePage(page.ID)
	t.Logf("Cleaned up test page")
}

func TestIntegration_DatabaseAddRow(t *testing.T) {
	client := getTestClient(t)

	dbID := os.Getenv("NTN_TEST_DATABASE_ID")
	if dbID == "" {
		t.Skip("NTN_TEST_DATABASE_ID not set")
	}

	// Create a new row in the database
	createReq := &models.PageCreateRequest{
		Parent: models.NewDatabaseParent(dbID),
		Properties: map[string]models.Property{
			// Most databases have a "Name" or "Title" property
			"Name": models.NewTitleProperty("Integration Test Row (can delete)"),
		},
	}

	page, err := client.CreatePage(createReq)
	if err != nil {
		// This might fail if the database doesn't have a "Name" property
		// That's OK for an integration test
		t.Logf("CreatePage() error (might be expected): %v", err)
		t.Skip("Could not create row - database might have different schema")
	}

	t.Logf("Created database row: %s", page.ID)
	t.Logf("URL: %s", page.URL)

	// Cleanup
	client.ArchivePage(page.ID)
	t.Logf("Cleaned up test row")
}
