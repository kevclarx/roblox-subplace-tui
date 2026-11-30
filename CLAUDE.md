This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

roblox-subplace-tui — a terminal UI (Bubble Tea) for finding the lowest-population
running server in a specific subplace of a Roblox game, then launching straight into
it via the `roblox://` deep link. Search is unauthenticated (Roblox's omni-search);
a `.ROBLOSECURITY`-authenticated favorites source is a deferred future input to the
same game picker, behind the `domain.GameSource` interface. Previously-launched
subplaces are remembered in a local Recents list for instant re-access.

## Build / Run

    go build ./...
    go vet ./...
    go test ./...
    go run ./cmd/roblox-subplace-tui

All of the above work inside the devcontainer (Linux). Launching the Roblox client
and the Windows registry preflight only function on the Windows host — the
devcontainer is Linux even though it's running on a Windows machine. Cross-compile
from inside the container, then run the result from a native host terminal:

    GOOS=windows GOARCH=amd64 go build -o bin/roblox-subplace-tui.exe ./cmd/roblox-subplace-tui

    # then, from a native PowerShell terminal on the Windows host (not docker exec,
    # not the VS Code integrated terminal if it's attached to the container):
    .\bin\roblox-subplace-tui.exe

## Coding Standards

- Go 1.27, gofmt + go vet clean
- `internal/` only; `cmd/roblox-subplace-tui/main.go` does wiring, no logic
- Lenient JSON structs stay inside `internal/robloxapi`; everything crossing into
  `internal/ui` is an `internal/domain` type
- OS-specific code is isolated via build-tagged files (`_windows.go` / `_other.go`
  stub), never a `runtime.GOOS` branch at the call site — `golang.org/x/sys/windows/registry`
  does not even compile under `GOOS=linux`
- `robloxapi.Client`'s per-endpoint base URLs are unexported fields (defaulting to
  the real hosts) specifically so unit tests can point them at an `httptest.Server`
  while still exercising the real pagination/retry/mapping code

## Project Structure

    cmd/roblox-subplace-tui/   # main.go — wiring only
    internal/
      domain/                  # GameSummary, Place, ServerInstance, FlatServerRow, RecentEntry, GameSource
      robloxapi/                # HTTP client: search, universe, places, servers, flatten+sort
      recents/                   # Recents persistence (JSON file in os.UserConfigDir())
      launcher/                    # roblox:// launch + Windows registry preflight
      ui/                           # Bubble Tea screens (home, subplace picker, server list), shared styles
    .devcontainer/               # Linux container — edit/build/test only, see Build/Run
    docs/screenshots/            # README walkthrough screenshots (captured manually on the host)

## Architecture

- **Three screens, one stack**: home (search + Recents) → subplace picker → server
  list. Root `ui.App` holds `[]tea.Model`; Escape pops back to the exact prior screen
  state. A search result pushes the subplace picker; picking a subplace there pushes
  the server list for just that one subplace. A Recents entry skips the picker
  entirely and jumps straight to its server list (see below).
- **Quit confirmation on the first screen**: Escape with nothing left to pop to
  (i.e. on the home screen) doesn't quit immediately — it sets `App.confirmingQuit`,
  which takes over `View()` with a centered dialog until the user presses Y/Enter
  (quit) or any other key (cancel, back to normal operation). Escape on a deeper
  screen still just pops, unaffected.
- **GameSource interface**: the home screen depends only on
  `domain.GameSource.Search(ctx, query) ([]GameSummary, error)`; `robloxapi`'s
  omni-search is the only implementation today. A future cookie-authenticated
  favorites source can implement the same interface without touching the UI.
- **One home screen, two data sources**: a blank query shows Recents; typing
  switches the same table/panel to debounced live search results. Not two screens.
- **Subplace picker has no live stats**: a "subplace" is a Place belonging to a
  universe (`develop.roblox.com/v1/universes/{id}/places`, confirmed unauthenticated
  even for universes you don't own). Roblox exposes no per-subplace aggregate player
  count, so this screen is names only (with a total subplace count in the header);
  real numbers only appear once you've picked one and reached its server list.
- **Server list is single-subplace and exhaustive**: fetches every running server
  for exactly one already-chosen place, following `nextPageCursor` to exhaustion
  (bounded by a generous defensive page cap, not a practical truncation point) so
  the user can page/scroll through the full live list — not a fanned-out,
  multi-subplace aggregate. The header shows the total server count.
- **Live auto-refresh is page-1-only by design**: the server list silently
  re-fetches every 10s (`refreshInterval` in `servers_screen.go`) so player
  counts/ping stay current, but the refresh fetch itself passes
  `ServerListOptions{MaxPages: 1}` — only the initial (non-refresh) load does
  the full exhaustive walk. This went through three iterations, not the
  original design: re-walking every page every second reliably tripped
  Roblox's rate limit for popular places (confirmed live against Slap
  Battles' root place — a full walk failed even with 5 retries of
  exponential backoff); switching the refresh itself to page-1-only helped
  but didn't fully fix it, since even a *single* request/second page-1 fetch
  against this endpoint was confirmed to trip the rate limit on its own,
  regardless of place size or popularity; 5s then also tripped it in
  practice — hence 10s for `refreshInterval`. Verified empirically (against
  Slap Battles) that page 1 is in fact globally ascending by player count
  relative to page 2, so it reliably surfaces the
  current lowest-population servers without the cost of the full walk. The
  panel header shows a live indicator ("● live — updated Ns ago, auto-refreshes
  every 10s") so this is visible, not implicit. A transient refresh failure
  keeps showing the last-known-good rows rather than blanking the screen, and
  `truncated` is only updated from the initial full load (a refresh reporting
  truncated=true is expected, not a real "list too big" signal). Driven by two
  self-rescheduling `tea.Tick` loops (`tickMsg` for the display clock,
  `refreshTickMsg` for the actual refetch), each carrying the originating
  screen's pointer so a tick that outlives its screen (user navigated away) is
  harmlessly ignored by whichever screen is active when it arrives — no
  explicit timer teardown needed.
- **429 resilience**: `robloxapi.Client.getWithRetry` retries HTTP 429s up to
  `maxRateLimitRetries` (5) with capped exponential backoff (500ms→5s,
  honoring `Retry-After` when present), and `ServersForPlace` paces itself
  with a small delay (`interPageDelay`, 200ms) between successive pages — both
  exist specifically because a full multi-page walk for a very popular place
  reliably trips Roblox's rate limit otherwise.
- **Recents is subplace-granular, not game-granular**: it remembers `(universeID,
  placeID, gameName, subplaceName)`, never a specific server instance (those are
  ephemeral) — selecting a Recents entry re-fetches that subplace's *current* live
  servers rather than trying to rejoin a specific past one.
- **Launch is fire-and-forget**: `roblox://experiences/start?placeId=&gameInstanceId=`
  always "succeeds" at the OS level even if nothing happens; the registry preflight
  is advisory only (never blocks), and the UI shows a static post-launch hint rather
  than attempting failure detection. The launcher uses `rundll32 url.dll,FileProtocolHandler`
  rather than `cmd /c start`, since the URI's literal `&` would otherwise be
  re-parsed by `cmd.exe` as a command separator.
- **Devcontainer/host split**: Windows-only code (the registry preflight) is
  compiled out on Linux via build tags; it's only exercised for real on the Windows
  host, per the Build/Run split above.

## Tech Stack

| Layer | Choice |
|---|---|
| Language | Go 1.27 |
| TUI | charmbracelet/bubbletea + lipgloss + bubbles (table, textinput) |
| HTTP | net/http + encoding/json, no third-party Roblox SDK |
| Windows registry | golang.org/x/sys/windows/registry |
| Recents storage | JSON file at `%AppData%\roblox-subplace-tui\recents.json` (via `os.UserConfigDir()`) |
