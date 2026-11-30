# roblox-subplace-tui

A terminal UI for finding the lowest-population running server in a specific
subplace of a Roblox game, then launching straight into it.

## How it works

The walkthrough below uses **Slap Battles** as a running example.

### 1. Find a game

Type a partial name on the home screen and live search results appear below
it. A blank query instead shows your **Recents** — below, the home screen is
showing a previously-launched Slap Battles subplace ready to jump back into.

![Home screen: Recents list](docs/screenshots/01-search.png)

### 2. Pick a subplace

Selecting a game shows every subplace (teleport destination) it has, by name
— the header shows the total count (71 for Slap Battles). Roblox doesn't
expose a live player count per subplace, so this screen is just names; pick
the one you want to join.

![Picking a subplace](docs/screenshots/02-subplaces.png)

### 3. Browse that subplace's servers

Every currently-running server for that one subplace, sorted ascending by
player count (least-populated first) with ping alongside, and the total
server count in the header. This list is **live** — it silently re-fetches
every 10 seconds so the numbers stay reasonably current while you decide, and
the panel shows "● live — updated Ns ago, auto-refreshes every 10s" so that's
visible rather than a surprise. The initial load fetches every page, so Page
Up/Page Down (and Home/End) work to flip through a long list; the
auto-refresh itself only re-checks the first page (confirmed to reliably
contain the lowest-population servers) rather than re-walking the whole
list every time. 10s was chosen after both 1s and 5s still tripped Roblox's
rate limit on their own, regardless of how small or popular the subplace was.

### 4. Pick a specific server instance

Move the highlighted selection with the arrow keys (or `w`/`s` on this
screen) to the server instance you want to join.

![Picking a specific low-population instance](docs/screenshots/03-pick-instance.png)

### 5. Launch

Press **Enter** to launch the Roblox client directly into that server via its
`roblox://experiences/start` deep link. This requires the Roblox client on
your machine to already be signed in — the tool doesn't handle login itself,
it just hands off to the installed client. If you aren't signed in, Roblox's
own login prompt will appear instead of joining directly; sign in there and
try again.

Press **Escape** at any point to go back a screen (server list → subplace
picker → search/Recents).

## Recents

Every subplace you launch is remembered locally. Clear the search box on the
home screen to see your Recents list and jump straight back into a
previously-used subplace's current servers — no need to search or re-pick
the subplace again.

## Build / Run

Development happens inside the project's VS Code devcontainer (Go is not
required on the host):

    go build ./...
    go vet ./...
    go test ./...
    go run ./cmd/roblox-subplace-tui

Launching the Roblox client and the registry install-check only make sense on
the Windows host, not inside the Linux devcontainer. Cross-compile from inside
the container, then run the result from a native PowerShell terminal on the
host:

    GOOS=windows GOARCH=amd64 go build -o bin/roblox-subplace-tui.exe ./cmd/roblox-subplace-tui

    # from a native PowerShell terminal on the Windows host:
    .\bin\roblox-subplace-tui.exe

See `CLAUDE.md` for the full architecture and coding standards.
