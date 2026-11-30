package robloxapi

import (
	"context"
	"sort"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

// FlattenSinglePlace fetches running servers for one known place (per opts
// — the caller decides full-exhaustive vs. a cheap page-1-only check) and
// wraps them into domain.FlatServerRow, sorted ascending by current player
// count (least-populated first) — client-side; verified empirically that
// Roblox's own sortOrder=Asc is in fact globally ascending across pages
// here, but we still sort defensively rather than trust it outright.
func (c *Client) FlattenSinglePlace(ctx context.Context, placeID int64, placeName string, opts ServerListOptions) ([]domain.FlatServerRow, bool, error) {
	servers, truncated, err := c.ServersForPlace(ctx, placeID, opts)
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
