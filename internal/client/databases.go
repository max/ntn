package client

import "github.com/mschoening/ntn/internal/models"

// GetDatabase retrieves a database by ID
func (c *Client) GetDatabase(databaseID string) (*models.Database, error) {
	var db models.Database
	if err := c.do("GET", "/databases/"+databaseID, nil, &db); err != nil {
		return nil, err
	}
	return &db, nil
}

// QueryDatabase queries a database with optional filters and sorts
func (c *Client) QueryDatabase(databaseID string, req *models.DatabaseQueryRequest) (*models.DatabaseQueryResponse, error) {
	var resp models.DatabaseQueryResponse
	if err := c.do("POST", "/databases/"+databaseID+"/query", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// QueryDatabaseAll retrieves all pages from a database (handles pagination)
func (c *Client) QueryDatabaseAll(databaseID string, req *models.DatabaseQueryRequest) ([]models.Page, error) {
	var allPages []models.Page

	for {
		resp, err := c.QueryDatabase(databaseID, req)
		if err != nil {
			return nil, err
		}

		allPages = append(allPages, resp.Results...)

		if !resp.HasMore {
			break
		}
		req.StartCursor = resp.NextCursor
	}

	return allPages, nil
}

// CreateDatabase creates a new database
func (c *Client) CreateDatabase(req *models.Database) (*models.Database, error) {
	var db models.Database
	if err := c.do("POST", "/databases", req, &db); err != nil {
		return nil, err
	}
	return &db, nil
}

// UpdateDatabase updates a database
func (c *Client) UpdateDatabase(databaseID string, req *models.Database) (*models.Database, error) {
	var db models.Database
	if err := c.do("PATCH", "/databases/"+databaseID, req, &db); err != nil {
		return nil, err
	}
	return &db, nil
}
