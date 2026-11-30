package ui

import "github.com/kevclarx/roblox-subplace-tui/internal/domain"

// gameSelectedMsg is emitted by homeScreen when a search result is chosen.
type gameSelectedMsg struct {
	game domain.GameSummary
}

// recentSelectedMsg is emitted by homeScreen when a Recents entry is
// chosen. This skips straight to the servers screen for that remembered
// subplace, bypassing the subplace picker (the whole point of Recents).
type recentSelectedMsg struct {
	entry domain.RecentEntry
}

// recentsLoadedMsg carries the result of loading Recents from disk.
type recentsLoadedMsg struct {
	entries []domain.RecentEntry
	err     error
}

// searchDebounceMsg fires once the debounce window elapses for a given
// input generation; stale generations (superseded by further typing) are
// dropped by the receiver.
type searchDebounceMsg struct {
	generation int
	query      string
}

// searchResultsMsg carries the result of a (debounced) search request.
type searchResultsMsg struct {
	query string
	games []domain.GameSummary
	err   error
}

// placesLoadedMsg carries the list of subplaces for a chosen game. There
// are no live stats here (Roblox exposes no per-subplace aggregate player
// count) — just names, used to pick which subplace's servers to view.
type placesLoadedMsg struct {
	places []domain.Place
	err    error
}

// placeSelectedMsg is emitted by subplacesScreen when a subplace is chosen.
type placeSelectedMsg struct {
	universeID int64
	gameName   string
	place      domain.Place
}

// tickMsg drives the server-list screen's "(Ns)" loading counter and
// "updated Ns ago" live indicator. The embedded screen pointer identifies
// which serversScreen instance scheduled it, so a tick that arrives after
// the user has navigated to a different screen is harmlessly ignored
// rather than needing explicit teardown.
type tickMsg struct {
	screen *serversScreen
}

// refreshTickMsg triggers a silent background refetch of the current
// server list every refreshInterval, so player counts/ping stay live
// without the user needing to re-select anything. Same stale-after-
// navigation guard as tickMsg.
type refreshTickMsg struct {
	screen *serversScreen
}

// serversLoadedMsg carries the sorted server list for one subplace.
// isRefresh distinguishes a background auto-refresh from the initial load,
// so a transient refresh failure can keep showing the last-known-good rows
// instead of blanking the screen.
type serversLoadedMsg struct {
	rows      []domain.FlatServerRow
	truncated bool
	err       error
	isRefresh bool
}

// launchedMsg is emitted after attempting to launch a server instance. A
// nil err only means the OS process started, not that Roblox actually
// joined — the UI always shows a static follow-up hint regardless.
type launchedMsg struct {
	row domain.FlatServerRow
	err error
}
