package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
	"github.com/kevclarx/roblox-subplace-tui/internal/recents"
	"github.com/kevclarx/roblox-subplace-tui/internal/robloxapi"
)

const searchDebounce = 250 * time.Millisecond

type homeMode int

const (
	modeRecents homeMode = iota
	modeSearch
)

var recentsColumns = []table.Column{
	{Title: "Game / Subplace", Width: 36},
	{Title: "Last Used", Width: 16},
}

var searchColumns = []table.Column{
	{Title: "Game", Width: 36},
	{Title: "Players", Width: 10},
}

// homeScreen is the opening screen. A blank query shows the Recents list;
// typing switches the same panel to debounced live search results. This is
// one screen with one table widget whose data source swaps underneath it,
// not two separate screens.
type homeScreen struct {
	client       *robloxapi.Client
	recentsStore *recents.Store

	width, height int

	input textinput.Model
	table table.Model

	mode homeMode

	recents    []domain.RecentEntry
	recentsErr error

	games     []domain.GameSummary
	searching bool
	searchErr error

	generation int
}

func newHomeScreen(client *robloxapi.Client, store *recents.Store, width, height int) *homeScreen {
	ti := textinput.New()
	ti.Placeholder = "Search for a game by name…"
	ti.Focus()
	ti.CharLimit = 64

	// Deliberately NOT binding w/s as list navigation on this screen: it
	// also has a text input, and a search query like "Slap Battles"
	// contains those letters — binding them as navigation would hijack
	// typing. Arrow keys still satisfy "arrow keys or wasd" here; WASD is
	// fully available on the server-list screen, which has no text input.
	km := table.DefaultKeyMap()
	km.LineUp = key.NewBinding(key.WithKeys("up"))
	km.LineDown = key.NewBinding(key.WithKeys("down"))

	t := table.New(
		table.WithColumns(recentsColumns),
		table.WithKeyMap(km),
		// bubbles/table gates ALL key handling (including Up/Down) behind
		// this flag, not just rendering — it must be focused for arrow-key
		// navigation to work even though the text input is what visually
		// looks focused. Table nav keys (up/down only on this screen; see
		// the km above) never collide with typing, so this is safe.
		table.WithFocused(true),
		table.WithHeight(contentHeight(height)),
	)
	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Foreground(accentColor)
	styles.Selected = styles.Selected.Reverse(true).Bold(false)
	t.SetStyles(styles)

	return &homeScreen{
		client:       client,
		recentsStore: store,
		width:        width,
		height:       height,
		input:        ti,
		table:        t,
		mode:         modeRecents,
	}
}

func (h *homeScreen) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, h.loadRecentsCmd())
}

func (h *homeScreen) loadRecentsCmd() tea.Cmd {
	store := h.recentsStore
	return func() tea.Msg {
		entries, err := store.Load()
		return recentsLoadedMsg{entries: entries, err: err}
	}
}

func (h *homeScreen) searchCmd(query string) tea.Cmd {
	client := h.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		games, err := client.Search(ctx, query)
		return searchResultsMsg{query: query, games: games, err: err}
	}
}

func (h *homeScreen) debounceCmd(generation int, query string) tea.Cmd {
	return tea.Tick(searchDebounce, func(time.Time) tea.Msg {
		return searchDebounceMsg{generation: generation, query: query}
	})
}

func (h *homeScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h.width, h.height = msg.Width, msg.Height
		h.table.SetHeight(contentHeight(h.height))
		return h, nil

	case recentsLoadedMsg:
		h.recents = msg.entries
		h.recentsErr = msg.err
		if h.mode == modeRecents {
			h.table.SetRows(renderRecentRows(h.recents, h.table.Cursor()))
		}
		return h, nil

	case searchDebounceMsg:
		if msg.generation != h.generation {
			return h, nil // superseded by further typing
		}
		h.searching = true
		return h, h.searchCmd(msg.query)

	case searchResultsMsg:
		if msg.query != h.input.Value() {
			return h, nil // stale result for a since-edited query
		}
		h.searching = false
		h.searchErr = msg.err
		h.games = msg.games
		if h.mode == modeSearch {
			h.table.SetRows(renderGameRows(h.games, h.table.Cursor()))
		}
		return h, nil

	case tea.KeyMsg:
		if msg.String() == "enter" {
			return h, h.handleEnter()
		}

		prevValue := h.input.Value()
		var inputCmd tea.Cmd
		h.input, inputCmd = h.input.Update(msg)

		var tableCmd tea.Cmd
		h.table, tableCmd = h.table.Update(msg)

		if h.input.Value() == prevValue {
			h.refreshTableRows()
			return h, tea.Batch(inputCmd, tableCmd)
		}

		h.generation++
		if h.input.Value() == "" {
			h.mode = modeRecents
			h.games = nil
			h.searching = false
			h.table.SetColumns(recentsColumns)
			h.table.SetRows(renderRecentRows(h.recents, 0))
			return h, inputCmd
		}

		h.mode = modeSearch
		h.table.SetColumns(searchColumns)
		gen := h.generation
		query := h.input.Value()
		return h, tea.Batch(inputCmd, h.debounceCmd(gen, query))
	}
	return h, nil
}

func (h *homeScreen) refreshTableRows() {
	switch h.mode {
	case modeRecents:
		h.table.SetRows(renderRecentRows(h.recents, h.table.Cursor()))
	case modeSearch:
		h.table.SetRows(renderGameRows(h.games, h.table.Cursor()))
	}
}

func (h *homeScreen) handleEnter() tea.Cmd {
	switch h.mode {
	case modeRecents:
		if len(h.recents) == 0 {
			return nil
		}
		entry := h.recents[h.table.Cursor()]
		return func() tea.Msg { return recentSelectedMsg{entry: entry} }
	case modeSearch:
		if len(h.games) == 0 {
			return nil
		}
		game := h.games[h.table.Cursor()]
		return func() tea.Msg { return gameSelectedMsg{game: game} }
	}
	return nil
}

func (h *homeScreen) View() string {
	header := titleStyle.Render(" roblox-subplace-tui ")

	panelTitle := "Recents"
	if h.mode == modeSearch {
		panelTitle = "Search Results"
	}

	var body string
	switch {
	case h.mode == modeSearch && h.searching:
		body = "Searching…"
	case h.mode == modeSearch && h.searchErr != nil:
		body = errStyle.Render(fmt.Sprintf("Search failed: %v", h.searchErr))
	case h.mode == modeSearch && len(h.games) == 0:
		body = "No games found."
	case h.mode == modeRecents && h.recentsErr != nil:
		body = errStyle.Render(fmt.Sprintf("Failed to load recents: %v", h.recentsErr))
	case h.mode == modeRecents && len(h.recents) == 0:
		body = "No recent subplaces yet — search for a game below to get started."
	default:
		body = h.table.View()
	}

	panel := panelStyle.Render(panelTitleStyle.Render(panelTitle) + "\n\n" + body)
	footer := hintStyle.Render("Type to search · ↑/↓ to move · Enter to select · Esc to quit")

	return strings.Join([]string{header, "", h.input.View(), "", panel, footer}, "\n")
}
