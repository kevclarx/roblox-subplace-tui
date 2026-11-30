package robloxapi

import (
	"context"
	"fmt"
	"net/url"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

type placesResponse struct {
	Data []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
	NextPageCursor string `json:"nextPageCursor"`
}

// PlacesForUniverse lists every place (the root place plus every subplace)
// belonging to a universe. Confirmed to work fully unauthenticated even for
// universes the caller doesn't own. Pagination is handled defensively even
// though it's unconfirmed whether this endpoint ever actually paginates for
// typical universe sizes.
func (c *Client) PlacesForUniverse(ctx context.Context, universeID int64) ([]domain.Place, error) {
	var places []domain.Place
	cursor := ""
	for {
		u := fmt.Sprintf("%s/universes/%d/places", c.placesBaseURL, universeID)
		if cursor != "" {
			u += "?cursor=" + url.QueryEscape(cursor)
		}

		var resp placesResponse
		if err := c.doJSON(ctx, u, &resp); err != nil {
			return nil, fmt.Errorf("places for universe %d: %w", universeID, err)
		}

		for _, p := range resp.Data {
			places = append(places, domain.Place{PlaceID: p.ID, Name: p.Name})
		}

		if resp.NextPageCursor == "" {
			return places, nil
		}
		cursor = resp.NextPageCursor
	}
}
