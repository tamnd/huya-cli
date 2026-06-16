// Package huya is the library behind the huya command: the HTTP client,
// request shaping, and typed data models for Huya (虎牙) live streaming.
//
// All endpoints are public cache.php JSON APIs. No authentication required.
// Requires Referer: https://www.huya.com/ and a Chrome User-Agent.
package huya

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Huya.
const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// Host is the site this client talks to.
const Host = "huya.com"

// BaseURL is the root every request is built from.
const BaseURL = "https://www." + Host

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to Huya over HTTP.
type Client struct {
	cfg  Config
	HTTP *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client with default config.
func NewClient() *Client {
	cfg := DefaultConfig()
	return &Client{
		cfg:  cfg,
		HTTP: &http.Client{Timeout: cfg.Timeout},
	}
}

// NewClientWithConfig returns a Client with the given config.
func NewClientWithConfig(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		HTTP: &http.Client{Timeout: cfg.Timeout},
	}
}

// Live returns currently live rooms. gameID=0 means global top list.
func (c *Client) Live(ctx context.Context, gameID, limit int) ([]Stream, error) {
	if limit <= 0 {
		limit = 20
	}
	perPage := 60
	if limit < perPage {
		perPage = limit
	}
	u := fmt.Sprintf("%s/cache.php?m=LiveList&do=getLiveListByPage&gameId=%d&tagAll=0&page=1&perPage=%d",
		c.cfg.BaseURL, gameID, perPage)
	b, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp wireLiveListResp
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("decode live list: %w", err)
	}
	if resp.Status != 200 {
		return nil, fmt.Errorf("huya API status %d", resp.Status)
	}
	out := make([]Stream, 0, len(resp.Data.Datas))
	for i, r := range resp.Data.Datas {
		if i >= limit {
			break
		}
		out = append(out, wireToStream(r, i+1))
	}
	return out, nil
}

// Room fetches a single live room by its numeric ID. It searches the global
// top list for the room.
func (c *Client) Room(ctx context.Context, id int64) (*Stream, error) {
	// Fetch enough rooms to find this ID; try the global top list
	u := fmt.Sprintf("%s/cache.php?m=LiveList&do=getLiveListByPage&gameId=0&tagAll=0&page=1&perPage=60",
		c.cfg.BaseURL)
	b, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp wireLiveListResp
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("decode room list: %w", err)
	}
	for i, r := range resp.Data.Datas {
		if r.ProfileRoom == id {
			s := wireToStream(r, i+1)
			return &s, nil
		}
	}
	return nil, ErrNotFound
}

// Games returns all available game categories.
func (c *Client) Games(ctx context.Context, limit int) ([]Game, error) {
	if limit <= 0 {
		limit = 50
	}
	u := fmt.Sprintf("%s/cache.php?m=Game&do=getGameList&page=1&perPage=%d", c.cfg.BaseURL, limit)
	b, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp wireGameListResp
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("decode game list: %w", err)
	}
	if resp.Status != 200 {
		return nil, fmt.Errorf("huya API status %d", resp.Status)
	}
	out := make([]Game, 0, len(resp.Data.Datas))
	for i, g := range resp.Data.Datas {
		if i >= limit {
			break
		}
		out = append(out, wireToGame(g, i+1))
	}
	return out, nil
}

// Search searches for live rooms by keyword via the Huya search page.
// Returns partial results from the live list matching the query in title or streamer name.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Stream, error) {
	if limit <= 0 {
		limit = 20
	}
	u := fmt.Sprintf("%s/search?keyword=%s&type=1&page=1", c.cfg.BaseURL, url.QueryEscape(query))
	b, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	// Parse embedded JSON from search page (falls back to HTML extraction)
	streams := parseSearchPage(b, query, limit)
	return streams, nil
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Referer", c.cfg.BaseURL+"/")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
