package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitlab.com/baglan-s/test-demo/internal/dto"
)

type NodeClient struct {
	host  string
	token string
	http  *http.Client
}

func NewNodeClient(host, token string) *NodeClient {
	return &NodeClient{
		host:  host,
		token: token,
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *NodeClient) GetStudent(ctx context.Context, id int) (*dto.Student, error) {
	url := fmt.Sprintf("%s/api/v1/students/%v", c.host, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("node api returned status %d", resp.StatusCode)
	}

	var s dto.Student
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return nil, err
	}

	return &s, nil
}
