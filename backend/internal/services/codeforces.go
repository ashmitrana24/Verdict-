package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

type CodeforcesClient struct {
	BaseURL    string
	HTTPClient *http.Client
	cache      map[string]cacheEntry
	mu         sync.RWMutex
}

type cacheEntry struct {
	data      interface{}
	expiresAt time.Time
}

func NewCodeforcesClient(baseURL string) *CodeforcesClient {
	return &CodeforcesClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		cache: make(map[string]cacheEntry),
	}
}

// CF API response types
type CFResponse struct {
	Status string          `json:"status"`
	Result json.RawMessage `json:"result"`
}

type CFUserInfo struct {
	Handle    string `json:"handle"`
	Rating    int    `json:"rating"`
	MaxRating int    `json:"maxRating"`
	Rank      string `json:"rank"`
	MaxRank   string `json:"maxRank"`
	Avatar    string `json:"avatar"`
	TitlePhoto string `json:"titlePhoto"`
}

type CFSubmission struct {
	ID                  int       `json:"id"`
	ContestID           int       `json:"contestId"`
	CreationTimeSeconds int64     `json:"creationTimeSeconds"`
	Problem             CFProblem `json:"problem"`
	Verdict             string    `json:"verdict"`
	ProgrammingLanguage string    `json:"programmingLanguage"`
}

type CFProblem struct {
	ContestID int      `json:"contestId"`
	Index     string   `json:"index"`
	Name      string   `json:"name"`
	Rating    int      `json:"rating"`
	Tags      []string `json:"tags"`
}

func (c *CodeforcesClient) getCached(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.cache[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.data, true
}

func (c *CodeforcesClient) setCache(key string, data interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{data: data, expiresAt: time.Now().Add(ttl)}
}

func (c *CodeforcesClient) fetch(endpoint string) (json.RawMessage, error) {
	url := fmt.Sprintf("%s/%s", c.BaseURL, endpoint)
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("CF API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var cfResp CFResponse
	if err := json.Unmarshal(body, &cfResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if cfResp.Status != "OK" {
		return nil, fmt.Errorf("CF API error: status=%s", cfResp.Status)
	}

	return cfResp.Result, nil
}

// GetUserInfo fetches user info from CF API
func (c *CodeforcesClient) GetUserInfo(handle string) (*CFUserInfo, error) {
	cacheKey := "user:" + handle
	if cached, ok := c.getCached(cacheKey); ok {
		return cached.(*CFUserInfo), nil
	}

	result, err := c.fetch(fmt.Sprintf("user.info?handles=%s", handle))
	if err != nil {
		return nil, err
	}

	var users []CFUserInfo
	if err := json.Unmarshal(result, &users); err != nil {
		return nil, fmt.Errorf("failed to parse user info: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("user not found: %s", handle)
	}

	c.setCache(cacheKey, &users[0], 10*time.Minute)
	return &users[0], nil
}

// GetUserSubmissions fetches recent submissions for a user
func (c *CodeforcesClient) GetUserSubmissions(handle string, count int) ([]CFSubmission, error) {
	cacheKey := fmt.Sprintf("submissions:%s:%d", handle, count)
	if cached, ok := c.getCached(cacheKey); ok {
		return cached.([]CFSubmission), nil
	}

	result, err := c.fetch(fmt.Sprintf("user.status?handle=%s&from=1&count=%d", handle, count))
	if err != nil {
		return nil, err
	}

	var submissions []CFSubmission
	if err := json.Unmarshal(result, &submissions); err != nil {
		return nil, fmt.Errorf("failed to parse submissions: %w", err)
	}

	c.setCache(cacheKey, submissions, 5*time.Minute)
	log.Printf("Fetched %d submissions for %s", len(submissions), handle)
	return submissions, nil
}
