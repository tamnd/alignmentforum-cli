// Package alignmentforum is the library behind the af command: the HTTP client,
// request shaping, and the typed data models for the Alignment Forum.
//
// The Alignment Forum runs on the LessWrong 2.0 codebase and exposes a public
// GraphQL endpoint at https://www.alignmentforum.org/graphql. No API key is
// required. The client sets a real User-Agent, paces requests, and retries
// 429/5xx with backoff.
package alignmentforum

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the Alignment Forum GraphQL endpoint base.
	DefaultBaseURL = "https://www.alignmentforum.org"

	// DefaultUserAgent identifies the client to the site.
	DefaultUserAgent = "af/dev (+https://github.com/tamnd/alignmentforum-cli)"
)

// ErrNotFound is returned when the API returns a null result for a lookup.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for Client.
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
		BaseURL:   DefaultBaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Alignment Forum GraphQL API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
	rate       time.Duration
	retries    int
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		userAgent:  cfg.UserAgent,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
	}
}

// graphql sends a GraphQL query and returns the raw data value from the
// response. It returns ErrNotFound when data is null and a descriptive error
// when the response carries GraphQL errors.
func (c *Client) graphql(ctx context.Context, query string) (json.RawMessage, error) {
	payload, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		data, retry, err := c.do(ctx, payload)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("graphql: %w", lastErr)
}

func (c *Client) do(ctx context.Context, payload []byte) (json.RawMessage, bool, error) {
	c.pace()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/graphql", bytes.NewReader(payload))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}

	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []gqlError      `json:"errors"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		return nil, false, fmt.Errorf("decode response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return nil, false, fmt.Errorf("graphql error: %s", envelope.Errors[0].Message)
	}
	if len(envelope.Data) == 0 || string(envelope.Data) == "null" {
		return nil, false, ErrNotFound
	}
	return envelope.Data, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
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

// PostsOptions controls the Posts query.
type PostsOptions struct {
	View   string // "top", "new", "best", "magic", "featured"
	Limit  int
	After  string // ISO date string e.g. "2024-01-01"; empty = no filter
	Search string // non-empty triggers search mode with view "magic"
}

// Posts returns a list of posts for the given options.
func (c *Client) Posts(ctx context.Context, opts PostsOptions) ([]Post, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}
	view := opts.View
	if view == "" {
		view = "new"
	}

	var termsParts []string
	termsParts = append(termsParts, fmt.Sprintf("limit: %d", limit))
	termsParts = append(termsParts, fmt.Sprintf(`view: "%s"`, view))
	if opts.After != "" {
		termsParts = append(termsParts, fmt.Sprintf(`after: "%s"`, opts.After))
	}
	if opts.Search != "" {
		termsParts = append(termsParts, fmt.Sprintf(`search: "%s"`, opts.Search))
	}
	terms := strings.Join(termsParts, ", ")

	query := fmt.Sprintf(`{
  posts(input: {terms: {%s}}) {
    results {
      _id title pageUrl postedAt score baseScore commentCount wordCount
      user { username displayName }
      tags { name }
    }
  }
}`, terms)

	data, err := c.graphql(ctx, query)
	if err != nil {
		return nil, err
	}

	var resp gqlPostsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode posts: %w", err)
	}

	out := make([]Post, len(resp.Posts.Results))
	for i, p := range resp.Posts.Results {
		out[i] = gqlPostToPost(&p, i+1)
	}
	return out, nil
}

// Post returns a single post by its _id.
func (c *Client) Post(ctx context.Context, id string) (Post, error) {
	query := fmt.Sprintf(`{
  post(input: {selector: {_id: "%s"}}) {
    result {
      _id title pageUrl postedAt score baseScore commentCount wordCount
      user { username displayName }
      tags { name }
    }
  }
}`, id)

	data, err := c.graphql(ctx, query)
	if err != nil {
		return Post{}, err
	}

	var resp gqlPostResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return Post{}, fmt.Errorf("decode post: %w", err)
	}
	if resp.Post.Result == nil {
		return Post{}, ErrNotFound
	}
	return gqlPostToPost(resp.Post.Result, 1), nil
}

// User returns a user profile by slug.
func (c *Client) User(ctx context.Context, slug string) (User, error) {
	query := fmt.Sprintf(`{
  user(input: {selector: {slug: "%s"}}) {
    result {
      _id username displayName bio karma postCount commentCount
    }
  }
}`, slug)

	data, err := c.graphql(ctx, query)
	if err != nil {
		return User{}, err
	}

	var resp gqlUserResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return User{}, fmt.Errorf("decode user: %w", err)
	}
	if resp.User.Result == nil {
		return User{}, ErrNotFound
	}
	return gqlUserToUser(resp.User.Result, slug, c.baseURL), nil
}
