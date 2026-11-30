// Package ui implements the Bubble Tea terminal interface: a home screen
// (search + Recents), a subplace-picker screen, and a server-list screen,
// navigated via a root screen stack so Escape always returns to the exact
// prior screen state.
package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
	"github.com/kevclarx/roblox-subplace-tui/internal/recents"
	"github.com/kevclarx/roblox-subplace-tui/internal/robloxapi"
)

// App is the root Bubble Tea model. It owns a stack of screens and
// intercepts Escape/quit and screen-transition messages globally rather
// than delegating navigation to each child screen.
type App struct {
	client       *robloxapi.Client
	recentsStore *recents.Store

	width, height int

	stack []tea.Model

	// confirmingQuit is set when Escape is pressed on the first screen
	// (nothing left to pop back to) — rather than quitting immediately, a
	// confirmation dialog takes over the view until the user confirms or
	// cancels.
	confirmingQuit bool
}

// NewApp builds the root model. Call tea.NewProgram(NewApp(...)) to run it.
func NewApp(client *robloxapi.Client, store *recents.Store) *App {
	return &App{client: client, recentsStore: store}
}

func (a *App) Init() tea.Cmd {
	home := newHomeScreen(a.client, a.recentsStore, a.width, a.height)
	a.stack = []tea.Model{home}
	return home.Init()
}

func (a *App) active() tea.Model {
	return a.stack[len(a.stack)-1]
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		var cmds []tea.Cmd
		for i, m := range a.stack {
			updated, cmd := m.Update(msg)
			a.stack[i] = updated
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		return a, tea.Batch(cmds...)

	case tea.KeyMsg:
		if a.confirmingQuit {
			switch msg.String() {
			case "y", "Y", "enter":
				return a, tea.Quit
			default:
				a.confirmingQuit = false
				return a, nil
			}
		}

		if msg.String() == "esc" {
			if len(a.stack) > 1 {
				a.stack = a.stack[:len(a.stack)-1]
				if home, ok := a.active().(*homeScreen); ok {
					return a, home.loadRecentsCmd()
				}
				return a, nil
			}
			a.confirmingQuit = true
			return a, nil
		}
		updated, cmd := a.active().Update(msg)
		a.stack[len(a.stack)-1] = updated
		return a, cmd

	case gameSelectedMsg:
		screen := newSubplacesScreen(a.client, msg.game, a.width, a.height)
		a.stack = append(a.stack, screen)
		return a, screen.Init()

	case placeSelectedMsg:
		screen := newServersScreen(a.client, a.recentsStore, msg.universeID, msg.gameName, msg.place, a.width, a.height)
		a.stack = append(a.stack, screen)
		return a, screen.Init()

	case recentSelectedMsg:
		// Recents remembers a specific subplace already, so this skips the
		// subplace-picker screen entirely and goes straight to its servers.
		place := domain.Place{PlaceID: msg.entry.PlaceID, Name: msg.entry.SubplaceName}
		screen := newServersScreen(a.client, a.recentsStore, msg.entry.UniverseID, msg.entry.GameName, place, a.width, a.height)
		a.stack = append(a.stack, screen)
		return a, screen.Init()

	default:
		updated, cmd := a.active().Update(msg)
		a.stack[len(a.stack)-1] = updated
		return a, cmd
	}
}

func (a *App) View() string {
	if a.confirmingQuit {
		return a.renderQuitConfirm()
	}
	return a.active().View()
}

func (a *App) renderQuitConfirm() string {
	box := quitConfirmStyle.Render("Quit roblox-subplace-tui?\n\nPress Y to confirm, any other key to cancel.")
	if a.width <= 0 || a.height <= 0 {
		return box
	}
	return lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, box)
}
