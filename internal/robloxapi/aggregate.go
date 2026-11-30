package robloxapi

import (
	"context"
	"sort"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

// FlattenSinglePlace fetches every running server for one known place and
// wraps them into domain.FlatServerRow, sorted ascending by current player
// count (least-populated first) — client-side, since the API's own
// sortOrder is known-unreliable.
func (c *Client) FlattenSinglePlace(ctx context.Context, placeID int64, placeName string) ([]domain.FlatServerRow, bool, error) {
	servers, truncated, err := c.ServersForPlace(ctx, placeID, ServerListOptions{})
	if err != nil {
		return nil, false, err
	}

	rows := make([]domain.FlatServerRow, 0, len(servers))
	for _, s := range servers {
		rows = append(rows, domain.FlatServerRow{
			PlaceID:    placeID,
			PlaceName:  placeName,
			JobID:      s.JobID,
			Playing:    s.Playing,
			MaxPlayers: s.MaxPlayers,
			Ping:       s.Ping,
		})
	}
	SortByPlayerCountAsc(rows)
	return rows, truncated, nil
}

// SortByPlayerCountAsc sorts rows ascending by current player count
// (least-populated first). Stable so rows with equal counts keep their
// original relative order rather than the API's unreliable sortOrder.
func SortByPlayerCountAsc(rows []domain.FlatServerRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].Playing < rows[j].Playing
	})
}
