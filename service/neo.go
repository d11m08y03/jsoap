// Package service implements the application's own REST and SOAP web services.
package service

import (
	"sync"

	"jsoap/client"
	"jsoap/domain"
)

// NeoService manages fetching and caching of NEO data.
// It acts as the data layer for both the REST and SOAP endpoints.
type NeoService struct {
	nasa  *client.NASAClient
	mu    sync.RWMutex
	cache map[string]domain.NeoList // keyed by "startDate:endDate"
}

func NewNeoService(nasa *client.NASAClient) *NeoService {
	return &NeoService{
		nasa:  nasa,
		cache: make(map[string]domain.NeoList),
	}
}

func (s *NeoService) GetNeoData(startDate, endDate string) (domain.NeoList, error) {
	key := startDate + ":" + endDate

	s.mu.RLock()
	if cached, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	feed, err := s.nasa.FetchNeoFeed(startDate, endDate)
	if err != nil {
		return domain.NeoList{}, err
	}

	list := client.FlattenFeed(feed)

	s.mu.Lock()
	s.cache[key] = list
	s.mu.Unlock()

	return list, nil
}
