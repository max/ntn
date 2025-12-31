package client

import "github.com/mschoening/ntn/internal/models"

func (c *Client) Search(req *models.SearchRequest) (*models.SearchResponse, error) {
	var resp models.SearchResponse
	if err := c.do("POST", "/search", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchPages searches for pages only
func (c *Client) SearchPages(query string, pageSize int) (*models.SearchResponse, error) {
	req := &models.SearchRequest{
		Query:    query,
		Filter:   models.NewPageFilter(),
		PageSize: pageSize,
	}
	return c.Search(req)
}

// SearchDatabases searches for databases only
func (c *Client) SearchDatabases(query string, pageSize int) (*models.SearchResponse, error) {
	req := &models.SearchRequest{
		Query:    query,
		Filter:   models.NewDatabaseFilter(),
		PageSize: pageSize,
	}
	return c.Search(req)
}
