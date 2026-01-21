package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const shodanAPIURL = "https://api.shodan.io"

type ShodanClient struct {
	APIKey string
	Client *http.Client
}

type HostInfo struct {
	IPStr        string   `json:"ip_str"`
	Hostnames    []string `json:"hostnames"`
	Location     Location `json:"location"`
	Ports        []int    `json:"ports"`
	OS           string   `json:"os"`
	Vulns        []string `json:"vulns"`
	Organization string   `json:"org"`
	Domains      []string `json:"domains"`
}

type Location struct {
	CountryCode string  `json:"country_code"`
	CountryName string  `json:"country_name"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type SearchResults struct {
	Matches []HostInfo `json:"matches"`
	Total   int        `json:"total"`
}

func NewShodanClient(apiKey string) *ShodanClient {
	return &ShodanClient{
		APIKey: apiKey,
		Client: &http.Client{},
	}
}

func (s *ShodanClient) makeRequest(endpoint string) ([]byte, error) {
	url := fmt.Sprintf("%s%s?key=%s", shodanAPIURL, endpoint, s.APIKey)

	resp, err := s.Client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

func (s *ShodanClient) HostInfo(ip string) (*HostInfo, error) {
	endpoint := fmt.Sprintf("/shodan/host/%s", ip)
	data, err := s.makeRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var host HostInfo
	if err := json.Unmarshal(data, &host); err != nil {
		return nil, fmt.Errorf("failed to parse host info: %v", err)
	}

	return &host, nil
}

func (s *ShodanClient) Search(query string, limit int) (*SearchResults, error) {
	endpoint := fmt.Sprintf("/shodan/host/search?q=%s&limit=%d", strings.ReplaceAll(query, " ", "+"), limit)
	data, err := s.makeRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var results SearchResults
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, fmt.Errorf("failed to parse search results: %v", err)
	}

	return &results, nil
}

func (s *ShodanClient) Count(query string) (int, error) {
	endpoint := fmt.Sprintf("/shodan/host/count?q=%s", strings.ReplaceAll(query, " ", "+"))
	data, err := s.makeRequest(endpoint)
	if err != nil {
		return 0, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return 0, fmt.Errorf("failed to parse count results: %v", err)
	}

	return int(result["count"].(float64)), nil
}
