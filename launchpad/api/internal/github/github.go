// Package github reads pull requests from the GitHub REST API.
//
// It works without a token for public repositories (60 requests an hour), and with GITHUB_TOKEN
// for higher limits and private repositories. Results are cached briefly so a busy portal does
// not burn through the rate limit.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ErrNotFound means the repository or pull request does not exist (or the token cannot see it).
var ErrNotFound = errors.New("github: not found")

// PullRequest is the part of a GitHub pull request Launchpad uses.
type PullRequest struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	State     string    `json:"state"` // "open" or "closed"
	Draft     bool      `json:"draft"`
	Author    string    `json:"author"`
	Branch    string    `json:"branch"`
	HeadSHA   string    `json:"headSha"`
	URL       string    `json:"url"`
	Labels    []string  `json:"labels"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// apiPullRequest is the JSON shape GitHub returns.
type apiPullRequest struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	State   string `json:"state"`
	Draft   bool   `json:"draft"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (a apiPullRequest) convert() PullRequest {
	labels := make([]string, 0, len(a.Labels))
	for _, l := range a.Labels {
		labels = append(labels, l.Name)
	}
	return PullRequest{
		Number: a.Number, Title: a.Title, State: a.State, Draft: a.Draft,
		Author: a.User.Login, Branch: a.Head.Ref, HeadSHA: a.Head.SHA,
		URL: a.HTMLURL, Labels: labels, UpdatedAt: a.UpdatedAt,
	}
}

// Client talks to the GitHub REST API.
type Client struct {
	BaseURL  string // default https://api.github.com
	Token    string // optional
	HTTP     *http.Client
	CacheTTL time.Duration // default 30s

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	at   time.Time
	body []byte
}

// NewClient returns a Client for api.github.com.
func NewClient(token string) *Client {
	return &Client{Token: token}
}

// ListOpen returns the open pull requests of repo ("owner/name"), most recently updated first.
func (c *Client) ListOpen(ctx context.Context, repo string) ([]PullRequest, error) {
	if err := checkRepo(repo); err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "/repos/"+repo+"/pulls?state=open&sort=updated&direction=desc&per_page=50")
	if err != nil {
		return nil, err
	}
	var raw []apiPullRequest
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("github: decoding pull requests: %w", err)
	}
	out := make([]PullRequest, 0, len(raw))
	for _, r := range raw {
		out = append(out, r.convert())
	}
	return out, nil
}

// Get returns one pull request of repo, open or closed.
func (c *Client) Get(ctx context.Context, repo string, number int) (PullRequest, error) {
	if err := checkRepo(repo); err != nil {
		return PullRequest{}, err
	}
	if number <= 0 {
		return PullRequest{}, ErrNotFound
	}
	body, err := c.get(ctx, fmt.Sprintf("/repos/%s/pulls/%d", repo, number))
	if err != nil {
		return PullRequest{}, err
	}
	var raw apiPullRequest
	if err := json.Unmarshal(body, &raw); err != nil {
		return PullRequest{}, fmt.Errorf("github: decoding pull request: %w", err)
	}
	return raw.convert(), nil
}

var repoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func checkRepo(repo string) error {
	if !repoRE.MatchString(repo) || strings.HasPrefix(repo, ".") || strings.Contains(repo, "/.") {
		return fmt.Errorf("github: repository must look like owner/name, got %q", repo)
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	ttl := c.CacheTTL
	if ttl == 0 {
		ttl = 30 * time.Second
	}
	c.mu.Lock()
	if e, ok := c.cache[path]; ok && time.Since(e.at) < ttl {
		c.mu.Unlock()
		return e.body, nil
	}
	c.mu.Unlock()

	base := c.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "launchpad")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("github: reading response: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			return nil, errors.New("github: rate limit reached, set GITHUB_TOKEN for a higher limit")
		}
		return nil, fmt.Errorf("github: access denied (HTTP %d)", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("github: unexpected HTTP %d", resp.StatusCode)
	}
	c.mu.Lock()
	if c.cache == nil {
		c.cache = map[string]cacheEntry{}
	}
	c.cache[path] = cacheEntry{at: time.Now(), body: body}
	c.mu.Unlock()
	return body, nil
}
