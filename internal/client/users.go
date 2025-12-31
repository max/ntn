package client

import "github.com/mschoening/ntn/internal/models"

func (c *Client) ListUsers() (*models.UsersListResponse, error) {
	var resp models.UsersListResponse
	if err := c.do("GET", "/users", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetUser(userID string) (*models.User, error) {
	var user models.User
	if err := c.do("GET", "/users/"+userID, nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) GetMe() (*models.User, error) {
	var user models.User
	if err := c.do("GET", "/users/me", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
