package robloxapi

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

// interPageDelay is a small pause between successive page requests within
// one ServersForPlace call. Fetching every page for a very popular place
// (hundreds of running servers) is several rapid sequential requests,
// which in practice trips Roblox's rate limit after only 3-4 of them —
// this pacing makes that much less likely in the first place, on top of
// getWithRetry's backoff for when it still happens.
const interPageDelay = 200 * time.Millisecond

// ServerListOptions bounds a ServersForPlace fetch.
type ServerListOptions struct {
	Limit    int // one of 10/25/50/100; defaults to 100 when unset
	MaxPages int // safety cap before truncation; defaults to 10 when unset
}

func (o ServerListOptions) normalized() ServerListOptions {
	switch o.Limit {
	case 10, 25, 50, 100:
	default:
		o.Limit = 100
	}
	if o.MaxPages <= 0 {
		// Fetch every page via nextPageCursor so the user can page/scroll
		// through the full live list, not just a truncated sample. The UI
		// only ever calls this for one already-chosen subplace at a time
		// (not fanned out across a whole universe), so following the
		// cursor to exhaustion is cheap. 50 pages (~5000 servers) is a
		// defensive ceiling against a pathological API bug, not a
		// practical truncation point — Roblox's server-list endpoint is
		// known to cap around ~700 servers per place in practice.
		o.MaxPages = 50
	}
	return o
}

type serversResponse struct {
	Data []struct {
		ID         string  `json:"id"`
		MaxPlayers int     `json:"maxPlayers"`
		Playing    int     `json:"playing"`
		Ping       int     `json:"ping"`
		FPS        float64 `json:"fps"`
	} `json:"data"`
	NextPageCursor string `json:"nextPageCursor"`
}

// ServersForPlace lists currently-running public server instances for one
// place. There is no Roblox API that aggregates player counts per place
// within a universe, so this must be called once per place. Returns
// truncated=true if opts.MaxPages was hit while more pages were still
// available, rather than fetching unbounded pages for a very chatty place.
func (c *Client) ServersForPlace(ctx context.Context, placeID int64, opts ServerListOptions) ([]domain.ServerInstance, bool, error) {
	opts = opts.normalized()

	var servers []domain.ServerInstance
	cursor := ""
	for page := 0; page < opts.MaxPages; page++ {
		u := fmt.Sprintf(
			"%s/games/%d/servers/Public?sortOrder=Asc&excludeFullGames=false&limit=%d",
			c.serversBaseURL, placeID, opts.Limit,
		)
		if cursor != "" {
			u += "&cursor=" + url.QueryEscape(cursor)
		}

		var resp serversResponse
		if err := c.doJSON(ctx, u, &resp); err != nil {
			return nil, false, fmt.Errorf("servers for place %d: %w", placeID, err)
		}

		for _, s := range resp.Data {
			servers = append(servers, domain.ServerInstance{
				JobID:      s.ID,
				Playing:    s.Playing,
				MaxPlayers: s.MaxPlayers,
				Ping:       s.Ping, // 0 = unknown/unreported; the UI renders "?"
				FPS:        s.FPS,
			})
		}

		if resp.NextPageCursor == "" {
			return servers, false, nil
		}
		cursor = resp.NextPageCursor

		select {
		case <-time.After(interPageDelay):
		case <-ctx.Done():
			return servers, false, ctx.Err()
		}
	}

	return servers, true, nil
}
