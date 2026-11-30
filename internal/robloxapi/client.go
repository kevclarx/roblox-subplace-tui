// Package robloxapi is a thin net/http client for the handful of
// unauthenticated Roblox web endpoints this tool needs. No third-party
// Roblox SDK is used — these endpoints are easy to call directly with
// net/http and encoding/json, and none of the available wrapper packages
// cover the omni-search / universe-places endpoints anyway.
package robloxapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const userAgent = "roblox-subplace-tui (https://github.com/kevclarx/roblox-subplace-tui)"

const (
	defaultSearchBaseURL   = "https://apis.roblox.com/search-api"
	defaultUniverseBaseURL = "https://apis.roblox.com/universes/v1"
	defaultPlacesBaseURL   = "https://develop.roblox.com/v1"
	defaultServersBaseURL  = "https://games.roblox.com/v1"
)

// Client talks to Roblox's public web APIs. Base URLs are overridable
// (unexported) so unit tests can point individual endpoints at an
// httptest.Server while exercising the real pagination/retry/mapping code,
// without needing a public test-only constructor.
type Client struct {
	http      *http.Client
	sessionID string

	searchBaseURL   string
	universeBaseURL string
	placesBaseURL   string
	serversBaseURL  string
}

// NewClient returns a Client. If h is nil, a default client with a 15s
// timeout is used.
func NewClient(h *http.Client) *Client {
	if h == nil {
		h = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{
		http:      h,
		sessionID: newSessionID(),

		searchBaseURL:   defaultSearchBaseURL,
		universeBaseURL: defaultUniverseBaseURL,
		placesBaseURL:   defaultPlacesBaseURL,
		serversBaseURL:  defaultServersBaseURL,
	}
}

// doJSON performs a GET request and decodes the JSON response into out.
func (c *Client) doJSON(ctx context.Context, url string, out interface{}) error {
	resp, err := c.getWithRetry(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("roblox api %s: unexpected status %d: %s", url, resp.StatusCode, string(body))
	}

	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("roblox api %s: decode response: %w", url, err)
	}
	return nil
}

// getWithRetry retries exactly once on HTTP 429, honoring Retry-After when
// present. FlattenUniverseServers fans out several concurrent requests and
// can realistically trip a rate limit, even though that's not explicitly
// part of the product spec.
func (c *Client) getWithRetry(ctx context.Context, url string) (*http.Response, error) {
	resp, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusTooManyRequests {
		return resp, nil
	}

	wait := 1 * time.Second
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, perr := strconv.Atoi(ra); perr == nil && secs > 0 {
			wait = time.Duration(secs) * time.Second
		}
	}
	resp.Body.Close()

	select {
	case <-time.After(wait):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return c.get(ctx, url)
}

func (c *Client) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	return c.http.Do(req)
}

// newSessionID generates a random v4-shaped UUID once per process, reused
// for every search request (mirroring how the web client scopes a single
// browsing session) rather than minting one per keystroke.
func newSessionID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
