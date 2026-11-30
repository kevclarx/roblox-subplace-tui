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
	"github.com/kevclarx/roblox-subplace-tui/internal/robloxapi"
)

// subplacesScreen lists every subplace (place) belonging to a chosen
// game's universe, by name only — Roblox exposes no per-subplace
// aggregate player count, so there's nothing live to show here. Picking
// one pushes the server-list screen scoped to that specific subplace.
type subplacesScreen struct {
	client *robloxapi.Client

	universeID int64
	gameName   string

	width, height int

	table  table.Model
	places []domain.Place

	loading bool
	loadErr error
}

func newSubplacesScreen(client *robloxapi.Client, game domain.GameSummary, width, height int) *subplacesScreen {
	km := table.DefaultKeyMap()
	km.LineUp = key.NewBinding(key.WithKeys("up", "k", "w"))
	km.LineDown = key.NewBinding(key.WithKeys("down", "j", "s"))

	cols := []table.Column{{Title: "Subplace", Width: 36}}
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

	return &subplacesScreen{
		client:     client,
		universeID: game.UniverseID,
		gameName:   game.Name,
		width:      width,
		height:     height,
		table:      t,
		loading:    true,
	}
}

func (s *subplacesScreen) Init() tea.Cmd {
	universeID := s.universeID
	client := s.client

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		places, err := client.PlacesForUniverse(ctx, universeID)
		return placesLoadedMsg{places: places, err: err}
	}
}

func (s *subplacesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height
		s.table.SetHeight(contentHeight(s.height))
		return s, nil

	case placesLoadedMsg:
		s.loading = false
		s.loadErr = msg.err
		s.places = msg.places
		s.table.SetRows(renderPlaceRows(s.places, 0))
		return s, nil

	case tea.KeyMsg:
		if msg.String() == "enter" {
			if len(s.places) == 0 {
				return s, nil
			}
			place := s.places[s.table.Cursor()]
			universeID := s.universeID
			gameName := s.gameName
			return s, func() tea.Msg {
				return placeSelectedMsg{universeID: universeID, gameName: gameName, place: place}
			}
		}
		var cmd tea.Cmd
		s.table, cmd = s.table.Update(msg)
		if len(s.places) > 0 {
			s.table.SetRows(renderPlaceRows(s.places, s.table.Cursor()))
		}
		return s, cmd
	}
	return s, nil
}

func (s *subplacesScreen) View() string {
	countLabel := ""
	if !s.loading {
		countLabel = fmt.Sprintf(" (%d subplace%s)", len(s.places), plural(len(s.places)))
	}
	header := titleStyle.Render(fmt.Sprintf(" %s — Subplaces%s ", s.gameName, countLabel))

	var body string
	switch {
	case s.loading:
		body = "Loading subplaces…"
	case s.loadErr != nil:
		body = errStyle.Render(fmt.Sprintf("Failed to load subplaces: %v", s.loadErr))
	case len(s.places) == 0:
		body = "No subplaces found for this game."
	default:
		body = s.table.View()
	}

	panel := panelStyle.Render(panelTitleStyle.Render("Subplaces") + "\n\n" + body)
	footer := hintStyle.Render("↑/↓ or w/s to move · Enter to view servers · Esc to go back")

	return strings.Join([]string{header, "", panel, footer}, "\n")
}
