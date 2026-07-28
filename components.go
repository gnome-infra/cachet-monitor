package cachet

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/sirupsen/logrus"
)

func UnmarshalComponents(data []byte) (Components, error) {
	var r Components
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Components) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

type Components struct {
	Meta Meta    `json:"meta"`
	Data []Datum `json:"data"`
}

type Datum struct {
	ID          int64       `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Link        string      `json:"link"`
	Status      int64       `json:"status"`
	Order       int64       `json:"order"`
	GroupID     int64       `json:"group_id"`
	CreatedAt   string      `json:"created_at"`
	UpdatedAt   string      `json:"updated_at"`
	DeletedAt   interface{} `json:"deleted_at"`
	Enabled     bool        `json:"enabled"`
	StatusName  string      `json:"status_name"`
	Tags        Tags        `json:"tags"`
}

type Tags struct {
	Empty *string `json:",omitempty"`
	Cpi   *string `json:"cpi,omitempty"`
}

type Meta struct {
	Pagination Pagination `json:"pagination"`
}

type Pagination struct {
	Total       int64 `json:"total"`
	Count       int64 `json:"count"`
	PerPage     int64 `json:"per_page"`
	CurrentPage int64 `json:"current_page"`
	TotalPages  int64 `json:"total_pages"`
	Links       Links `json:"links"`
}

type Links struct {
	NextPage     interface{} `json:"next_page"`
	PreviousPage interface{} `json:"previous_page"`
}

type ComponentUpdate struct {
	ID     int `json:"id"`
	Status int `json:"status"`
}

type ComponentResponse struct {
	ID         string              `json:"id"`
	Type       string              `json:"type"`
	Attributes ComponentAttributes `json:"attributes"`
}

type ComponentAttributes struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Link        *string  `json:"link"`
	Order       *int     `json:"order"`
	Status      Status   `json:"status"`
	Enabled     bool     `json:"enabled"`
	Meta        []string `json:"meta"`
	Created     TimeInfo `json:"created"`
	Updated     TimeInfo `json:"updated"`
}

type TimeInfo struct {
	Human  string `json:"human"`
	String string `json:"string"`
}

type Status struct {
    Human string `json:"human"`
    Value int    `json:"value"`
}

// GetStatus fetches the current status of the component from the API
func (c *ComponentUpdate) GetStatus(cfg *CachetMonitor) (int, error) {
	if c.ID == 0 {
		return 0, fmt.Errorf("component ID is required")
	}

	resp, body, err := cfg.API.NewRequest("GET", "/components/"+strconv.Itoa(c.ID), nil)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch component: %v", err)
	}

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("invalid status code %d: component ID %v not found", resp.StatusCode, c.ID)
	}

	var response ComponentResponse
	if err := json.Unmarshal(body.Data, &response); err != nil {
		return 0, fmt.Errorf("failed to parse component data: %v", err)
	}

	return response.Attributes.Status.Value, nil
}

// UpdateStatus updates the component's status in the API
func (c *ComponentUpdate) UpdateStatus(cfg *CachetMonitor) error {
	if c.ID == 0 {
		return fmt.Errorf("component ID is required")
	}

	// Get current status
	currentStatus, err := c.GetStatus(cfg)
	if err != nil {
		return fmt.Errorf("failed to get current status: %v", err)
	}

	// No need to update if status hasn't changed
	if currentStatus == c.Status {
		return nil
	}

	jsonBytes, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal update data: %v", err)
	}

	// Send update request
	resp, _, err := cfg.API.NewRequest(
		"PUT",
		fmt.Sprintf("/components/%d", c.ID),
		jsonBytes,
	)
	if err != nil {
		return fmt.Errorf("failed to send update request: %v", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to update component status: HTTP %d", resp.StatusCode)
	}

	logrus.WithFields(logrus.Fields{
		"componentID": c.ID,
		"oldStatus":   currentStatus,
		"newStatus":   c.Status,
	}).Info("Component status updated")

	return nil
}
