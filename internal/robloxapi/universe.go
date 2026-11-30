package robloxapi

import (
	"context"
	"fmt"
)

type universeResponse struct {
	UniverseID int64 `json:"universeId"`
}

// UniverseForPlace resolves a placeId to its owning universeId. Not needed
// for the v1 search path (omni-search already returns universeId directly),
// but kept as a building block for future game sources that only have a
// placeId (e.g. a favorites list keyed by place).
func (c *Client) UniverseForPlace(ctx context.Context, placeID int64) (int64, error) {
	u := fmt.Sprintf("%s/places/%d/universe", c.universeBaseURL, placeID)
	var resp universeResponse
	if err := c.doJSON(ctx, u, &resp); err != nil {
		return 0, fmt.Errorf("universe for place %d: %w", placeID, err)
	}
	return resp.UniverseID, nil
}
