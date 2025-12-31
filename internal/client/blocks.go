package client

import (
	"net/url"
	"strconv"

	"github.com/mschoening/not/internal/models"
)

// GetBlock retrieves a block by ID
func (c *Client) GetBlock(blockID string) (*models.Block, error) {
	var block models.Block
	if err := c.do("GET", "/blocks/"+blockID, nil, &block); err != nil {
		return nil, err
	}
	return &block, nil
}

// GetBlockChildren retrieves children of a block
func (c *Client) GetBlockChildren(blockID string, startCursor string, pageSize int) (*models.BlocksListResponse, error) {
	path := "/blocks/" + blockID + "/children"

	params := url.Values{}
	if startCursor != "" {
		params.Set("start_cursor", startCursor)
	}
	if pageSize > 0 {
		params.Set("page_size", strconv.Itoa(pageSize))
	}
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp models.BlocksListResponse
	if err := c.do("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetBlockChildrenAll retrieves all children of a block (handles pagination)
func (c *Client) GetBlockChildrenAll(blockID string) ([]models.Block, error) {
	var allBlocks []models.Block
	var cursor string

	for {
		resp, err := c.GetBlockChildren(blockID, cursor, 100)
		if err != nil {
			return nil, err
		}

		allBlocks = append(allBlocks, resp.Results...)

		if !resp.HasMore {
			break
		}
		cursor = resp.NextCursor
	}

	return allBlocks, nil
}

// GetBlockChildrenRecursive retrieves all children recursively
func (c *Client) GetBlockChildrenRecursive(blockID string) ([]models.Block, error) {
	blocks, err := c.GetBlockChildrenAll(blockID)
	if err != nil {
		return nil, err
	}

	var result []models.Block
	for _, block := range blocks {
		result = append(result, block)
		if block.HasChildren {
			children, err := c.GetBlockChildrenRecursive(block.ID)
			if err != nil {
				return nil, err
			}
			result = append(result, children...)
		}
	}

	return result, nil
}

// AppendBlockChildren appends children to a block
func (c *Client) AppendBlockChildren(blockID string, children []models.Block) (*models.BlocksListResponse, error) {
	req := models.BlockAppendRequest{
		Children: children,
	}
	var resp models.BlocksListResponse
	if err := c.do("PATCH", "/blocks/"+blockID+"/children", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateBlock updates a block
func (c *Client) UpdateBlock(blockID string, block *models.Block) (*models.Block, error) {
	var resp models.Block
	if err := c.do("PATCH", "/blocks/"+blockID, block, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteBlock deletes (archives) a block
func (c *Client) DeleteBlock(blockID string) (*models.Block, error) {
	var block models.Block
	if err := c.do("DELETE", "/blocks/"+blockID, nil, &block); err != nil {
		return nil, err
	}
	return &block, nil
}
