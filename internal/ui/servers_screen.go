package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
	"github.com/kevclarx/roblox-subplace-tui/internal/launcher"
	"github.com/kevclarx/roblox-subplace-tui/internal/recents"
	"github.com/kevclarx/roblox-subplace-tui/internal/robloxapi"
)

// refreshInterval is how often the server list silently re-fetches so
// player counts/ping stay live while the user is browsing it. Both 1s and
// 5s were tried and reverted: sustained polling against this endpoint at
// either cadence was enough on its own to trip Roblox's rate limit,
// independent of pagination or how popular the place is — retry/backoff
// can't fix that since retrying just spends more of an already-exhausted
// budget. 10s gives the rate limiter more reliable room to recover between
// requests.
const refreshInterval = 10 * time.Second

// serversScreen shows one subplace's currently running server instances —
// every page, following nextPageCursor to exhaustion, so the user can
// scroll/page through the full live list (bubbles/table's default
// PageUp/PageDown/Home/End bindings are left untouched for exactly this) —
// sorted ascending by player count, and auto-refreshes on a timer so the
// list stays live while the user decides.
type serversScreen struct {
	client       *robloxapi.Client
	recentsStore *recents.Store

	universeID int64
	gameName   string
	place      domain.Place

	width, height int

	table table.Model
	rows  []domain.FlatServerRow

	loading     bool
	loadStarted time.Time
	loadErr     error
	truncated   bool
	refreshing  bool
	lastUpdated time.Time

	launchErr  error
	launchHint string
}

func newServersScreen(client *robloxapi.Client, store *recents.Store, universeID int64, gameName string, place domain.Place, width, height int) *serversScreen {
	s := &serversScreen{
		client:       client,
		recentsStore: store,
		universeID:   universeID,
		gameName:     gameName,
		place:        place,
		width:        width,
		height:       height,
		loading:      true,
	}
	s.table = newServerTable(height)
	return s
}

func newServerTable(height int) table.Model {
	// WASD is fully available here (no text input on this screen to
	// conflict with the letters w/s). PageUp/PageDown/Home/End etc. are
	// left at their DefaultKeyMap bindings so a long server list can be
	// flipped through a page at a time, not just scrolled line-by-line.
	km := table.DefaultKeyMap()
	km.LineUp = key.NewBinding(key.WithKeys("up", "k", "w"))
	km.LineDown = key.NewBinding(key.WithKeys("down", "j", "s"))

	cols := []table.Column{
		{Title: "Subplace", Width: 28},
		{Title: "Players", Width: 12},
		{Title: "Ping", Width: 8},
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithKeyMap(km),
		table.WithFocused(true),
		table.WithHeight(contentHeight(height)),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Foreground(accentColor)
	styles.Selected = styles.Selected.Reverse(true).Bold(false)
	t.SetStyles(styles)

	return t
}

func (s *serversScreen) Init() tea.Cmd {
	s.loadStarted = time.Now()
	return tea.Batch(s.fetchCmd(false), s.tickCmd())
}

// tickCmd drives the "(Ns)" loading counter and the "updated Ns ago" live
// indicator, rescheduling itself every second. A tick that arrives after
// this screen is no longer active is harmlessly ignored by whichever
// screen IS active (see the identity check in Update), so it needs no
// explicit teardown.
func (s *serversScreen) tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{screen: s} })
}

// refreshTickCmd schedules the next silent background refetch.
func (s *serversScreen) refreshTickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg { return refreshTickMsg{screen: s} })
}

func (s *serversScreen) fetchCmd(isRefresh bool) tea.Cmd {
	client := s.client
	placeID := s.place.PlaceID
	placeName := s.place.Name

	// The initial load fetches every page (so Page Up/Down browsing works
	// on the complete list). The recurring 1s auto-refresh only re-checks
	// page 1: verified empirically that Roblox's sortOrder=Asc is globally
	// ascending across the page boundary here, so page 1 alone reliably
	// contains the current lowest-population servers — and fetching just
	// one page avoids re-running the full, many-page walk (which trips
	// Roblox's rate limit for very popular places) every single second.
	opts := robloxapi.ServerListOptions{}
	if isRefresh {
		opts.MaxPages = 1
	}

	return func() tea.Msg {
		// Generous timeout: a full exhaustive fetch for a very popular place
		// (many pages) now paces itself and retries 429s with backoff rather
		// than failing fast, so it can legitimately take tens of seconds.
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		rows, truncated, err := client.FlattenSinglePlace(ctx, placeID, placeName, opts)
		return serversLoadedMsg{rows: rows, truncated: truncated, err: err, isRefresh: isRefresh}
	}
}

func (s *serversScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height
		s.table.SetHeight(contentHeight(s.height))
		return s, nil

	case serversLoadedMsg:
		s.loading = false
		s.refreshing = false
		s.loadErr = msg.err
		if !msg.isRefresh {
			// A refresh deliberately only fetches page 1, which reports
			// truncated=true whenever there's more than one page — that's
			// expected refresh behavior, not a real "list too big" signal,
			// so only the initial full load updates this.
			s.truncated = msg.truncated
		}
		if msg.err == nil {
			s.rows = msg.rows
			s.lastUpdated = time.Now()
		}
		cursor := s.table.Cursor()
		if cursor >= len(s.rows) {
			cursor = 0
		}
		s.table.SetRows(renderServerRows(s.rows, cursor))
		return s, s.refreshTickCmd()

	case refreshTickMsg:
		if msg.screen != s {
			return s, nil // stale tick from a screen the user has since navigated away from
		}
		s.refreshing = true
		return s, s.fetchCmd(true)

	case tickMsg:
		if msg.screen != s {
			return s, nil
		}
		return s, s.tickCmd()

	case launchedMsg:
		s.launchErr = msg.err
		s.launchHint = "If nothing happened or you were prompted to log in, open the Roblox client, sign in, then try again."
		return s, nil

	case tea.KeyMsg:
		if msg.String() == "enter" {
			if len(s.rows) == 0 {
				return s, nil
			}
			row := s.rows[s.table.Cursor()]
			return s, s.launchCmd(row)
		}
		var cmd tea.Cmd
		s.table, cmd = s.table.Update(msg)
		if len(s.rows) > 0 {
			s.table.SetRows(renderServerRows(s.rows, s.table.Cursor()))
		}
		return s, cmd
	}
	return s, nil
}

func (s *serversScreen) launchCmd(row domain.FlatServerRow) tea.Cmd {
	universeID := s.universeID
	gameName := s.gameName
	store := s.recentsStore

	return func() tea.Msg {
		err := launcher.Launch(row.PlaceID, row.JobID)
		if err == nil && store != nil {
			_ = store.Add(domain.RecentEntry{
				UniverseID:   universeID,
				PlaceID:      row.PlaceID,
				GameName:     gameName,
				SubplaceName: row.PlaceName,
				LastUsed:     time.Now(),
			})
		}
		return launchedMsg{row: row, err: err}
	}
}

func (s *serversScreen) View() string {
	countLabel := ""
	if !s.loading {
		countLabel = fmt.Sprintf(" (%d server%s)", len(s.rows), plural(len(s.rows)))
	}
	header := titleStyle.Render(fmt.Sprintf(" %s — %s%s ", s.gameName, s.place.Name, countLabel))

	var body string
	switch {
	case s.loading:
		elapsed := int(time.Since(s.loadStarted).Round(time.Second).Seconds())
		body = fmt.Sprintf("Loading servers… (%ds)", elapsed)
	case s.loadErr != nil && s.lastUpdated.IsZero():
		body = errStyle.Render(fmt.Sprintf("Failed to load servers: %v", s.loadErr))
	case len(s.rows) == 0:
		body = "No active public servers found for this subplace right now."
	default:
		body = s.table.View()
	}

	panelTitle := panelTitleStyle.Render("Servers (lowest population first)")
	if !s.lastUpdated.IsZero() {
		status := "●"
		if s.refreshing {
			status = "◐ refreshing…"
		}
		secsAgo := int(time.Since(s.lastUpdated).Round(time.Second).Seconds())
		panelTitle += hintStyle.Render(fmt.Sprintf("  %s live — updated %ds ago, auto-refreshes every %ds", status, secsAgo, int(refreshInterval.Seconds())))
	}

	panel := panelStyle.Render(panelTitle + "\n\n" + body)

	var footer []string
	if s.truncated {
		footer = append(footer, hintStyle.Render("Server list truncated at a defensive page cap — showing what was fetched."))
	}
	if s.loadErr != nil && !s.lastUpdated.IsZero() {
		footer = append(footer, errStyle.Render(fmt.Sprintf("Last refresh failed: %v (showing previous results)", s.loadErr)))
	}
	if s.launchHint != "" {
		footer = append(footer, hintStyle.Render(s.launchHint))
	}
	if s.launchErr != nil {
		footer = append(footer, errStyle.Render(fmt.Sprintf("Launch error: %v", s.launchErr)))
	}
	footer = append(footer, hintStyle.Render("↑/↓ or w/s to move · PgUp/PgDn to page · Enter to launch · Esc to go back"))

	return strings.Join([]string{header, "", panel, strings.Join(footer, "\n")}, "\n")
}
