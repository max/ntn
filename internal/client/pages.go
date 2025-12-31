package client

import "github.com/mschoening/not/internal/models"

// GetPage retrieves a page by ID
func (c *Client) GetPage(pageID string) (*models.Page, error) {
	var page models.Page
	if err := c.do("GET", "/pages/"+pageID, nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// CreatePage creates a new page
func (c *Client) CreatePage(req *models.PageCreateRequest) (*models.Page, error) {
	var page models.Page
	if err := c.do("POST", "/pages", req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// UpdatePage updates a page's properties
func (c *Client) UpdatePage(pageID string, req *models.PageUpdateRequest) (*models.Page, error) {
	var page models.Page
	if err := c.do("PATCH", "/pages/"+pageID, req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// ArchivePage archives (soft deletes) a page
func (c *Client) ArchivePage(pageID string) (*models.Page, error) {
	archived := true
	req := &models.PageUpdateRequest{
		Archived: &archived,
	}
	return c.UpdatePage(pageID, req)
}

// RestorePage restores an archived page
func (c *Client) RestorePage(pageID string) (*models.Page, error) {
	archived := false
	req := &models.PageUpdateRequest{
		Archived: &archived,
	}
	return c.UpdatePage(pageID, req)
}

// TrashPage moves a page to trash
func (c *Client) TrashPage(pageID string) (*models.Page, error) {
	inTrash := true
	req := &models.PageUpdateRequest{
		InTrash: &inTrash,
	}
	return c.UpdatePage(pageID, req)
}

// GetPageProperty retrieves a specific property from a page (for paginated properties)
func (c *Client) GetPageProperty(pageID, propertyID string) (*models.Property, error) {
	var prop models.Property
	if err := c.do("GET", "/pages/"+pageID+"/properties/"+propertyID, nil, &prop); err != nil {
		return nil, err
	}
	return &prop, nil
}
