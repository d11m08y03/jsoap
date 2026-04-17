// Package client provides HTTP clients for external web services.
package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"jsoap/domain"
)

// NASAClient fetches Near Earth Object data from the NASA API.
type NASAClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func NewNASAClient(apiKey string) *NASAClient {
	if apiKey == "" {
		apiKey = "DEMO_KEY"
	}
	return &NASAClient{
		APIKey:  apiKey,
		BaseURL: "https://api.nasa.gov/neo/rest/v1",
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// FetchNeoFeed retrieves NEO data for the given date range.
// Dates must be YYYY-MM-DD format. NASA limits the range to 7 days.
func (c *NASAClient) FetchNeoFeed(startDate, endDate string) (*domain.NeoFeed, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date format (expected YYYY-MM-DD): %s", startDate)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end_date format (expected YYYY-MM-DD): %s", endDate)
	}
	if end.Before(start) {
		return nil, fmt.Errorf("end_date must be after start_date")
	}
	if end.Sub(start).Hours() > 7*24 {
		return nil, fmt.Errorf("date range cannot exceed 7 days (NASA API limit)")
	}

	url := fmt.Sprintf("%s/feed?start_date=%s&end_date=%s&api_key=%s",
		c.BaseURL, startDate, endDate, c.APIKey)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("nasa request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("nasa returned %d: %s", resp.StatusCode, body)
	}

	var feed domain.NeoFeed
	if err := json.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("decoding nasa response: %w", err)
	}
	return &feed, nil
}

// FlattenFeed converts the date-keyed map from the NASA API into a flat list.
func FlattenFeed(feed *domain.NeoFeed) domain.NeoList {
	var objects []domain.NeoObject
	for _, dayObjects := range feed.Objects {
		objects = append(objects, dayObjects...)
	}
	return domain.NeoList{
		Count:   len(objects),
		Objects: objects,
	}
}
