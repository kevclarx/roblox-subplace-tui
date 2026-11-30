package robloxapi

import (
	"context"
	"fmt"
	"net/url"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

type omniSearchResponse struct {
	SearchResults []struct {
		Contents []struct {
			UniverseID  int64  `json:"universeId"`
			RootPlaceID int64  `json:"rootPlaceId"`
			Name        string `json:"name"`
			PlayerCount int    `json:"playerCount"`
		} `json:"contents"`
	} `json:"searchResults"`
}

// Search implements domain.GameSource using Roblox's omni-search endpoint.
// Results are filtered to entries that actually carry a universeId and
// rootPlaceId, since omni-search mixes in non-game result "chip" types.
func (c *Client) Search(ctx context.Context, query string) ([]domain.GameSummary, error) {
	u := fmt.Sprintf(
		"%s/omni-search?searchQuery=%s&sessionId=%s",
		c.searchBaseURL, url.QueryEscape(query), url.QueryEscape(c.sessionID),
	)

	var resp omniSearchResponse
	if err := c.doJSON(ctx, u, &resp); err != nil {
		return nil, fmt.Errorf("search %q: %w", query, err)
	}

	var games []domain.GameSummary
	for _, group := range resp.SearchResults {
		for _, item := range group.Contents {
			if item.UniverseID == 0 || item.RootPlaceID == 0 {
				continue
			}
			games = append(games, domain.GameSummary{
				UniverseID:  item.UniverseID,
				RootPlaceID: item.RootPlaceID,
				Name:        item.Name,
				PlayerCount: item.PlayerCount,
			})
		}
	}
	return games, nil
}
