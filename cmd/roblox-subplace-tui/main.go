// Command roblox-subplace-tui is a terminal UI for finding the
// lowest-population running server across a Roblox game's subplaces and
// launching directly into it.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/kevclarx/roblox-subplace-tui/internal/recents"
	"github.com/kevclarx/roblox-subplace-tui/internal/robloxapi"
	"github.com/kevclarx/roblox-subplace-tui/internal/ui"
)

func main() {
	store, err := recents.NewStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "roblox-subplace-tui: failed to open recents store: %v\n", err)
		os.Exit(1)
	}

	client := robloxapi.NewClient(nil)
	app := ui.NewApp(client, store)

	if _, err := tea.NewProgram(app, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "roblox-subplace-tui: %v\n", err)
		os.Exit(1)
	}
}
