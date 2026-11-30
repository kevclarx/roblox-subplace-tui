package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

const gutterSelected = "▸ "
const gutterPlain = "  "

// contentHeight reserves room for the title, panel borders/padding, and
// footer hint so the table doesn't overflow the terminal.
func contentHeight(totalHeight int) int {
	h := totalHeight - 10
	if h < 5 {
		h = 5
	}
	return h
}

// truncateName trims a display name to at most max characters, so long
// game/subplace names don't blow out column widths.
func truncateName(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 1 {
		return s[:max]
	}
	return s[:max-1] + "…"
}

func gutter(i, cursor int) string {
	if i == cursor {
		return gutterSelected
	}
	return gutterPlain
}

// plural returns "s" unless n is exactly 1, for simple "N thing(s)" labels.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// renderServerRows builds table rows for the server-list screen. The
// explicit gutter prefix (in addition to the table's own Reverse-styled
// selection) keeps the current row visible even on a no-color terminal.
func renderServerRows(rows []domain.FlatServerRow, cursor int) []table.Row {
	out := make([]table.Row, 0, len(rows))
	for i, r := range rows {
		ping := "?"
		if r.Ping > 0 {
			ping = fmt.Sprintf("%dms", r.Ping)
		}
		players := fmt.Sprintf("%d/%d", r.Playing, r.MaxPlayers)
		out = append(out, table.Row{gutter(i, cursor) + truncateName(r.PlaceName, 26), players, ping})
	}
	return out
}

// renderGameRows builds table rows for search results on the home screen.
func renderGameRows(games []domain.GameSummary, cursor int) []table.Row {
	out := make([]table.Row, 0, len(games))
	for i, g := range games {
		out = append(out, table.Row{gutter(i, cursor) + truncateName(g.Name, 30), fmt.Sprintf("%d", g.PlayerCount)})
	}
	return out
}

// renderPlaceRows builds table rows for the subplace-picker screen.
func renderPlaceRows(places []domain.Place, cursor int) []table.Row {
	out := make([]table.Row, 0, len(places))
	for i, p := range places {
		out = append(out, table.Row{gutter(i, cursor) + truncateName(p.Name, 34)})
	}
	return out
}

// renderRecentRows builds table rows for the Recents list on the home screen.
func renderRecentRows(entries []domain.RecentEntry, cursor int) []table.Row {
	out := make([]table.Row, 0, len(entries))
	for i, e := range entries {
		label := fmt.Sprintf("%s — %s", e.GameName, e.SubplaceName)
		out = append(out, table.Row{gutter(i, cursor) + truncateName(label, 34), e.LastUsed.Format("Jan 2 15:04")})
	}
	return out
}
