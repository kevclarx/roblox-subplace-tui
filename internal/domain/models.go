package domain

import "time"

// GameSummary identifies a Roblox game/universe found via search.
type GameSummary struct {
	UniverseID  int64
	RootPlaceID int64
	Name        string
	PlayerCount int
}

// Place is one place (root or subplace) belonging to a universe.
type Place struct {
	PlaceID int64
	Name    string
}

// ServerInstance is one currently-running server for a specific place.
type ServerInstance struct {
	JobID      string
	Playing    int
	MaxPlayers int
	Ping       int // 0 means unknown/unreported
	FPS        float64
}

// FlatServerRow is a ServerInstance flattened with its owning place's identity,
// ready for display in a single sorted list across an entire universe (or a
// single place, in the Recents shortcut path).
type FlatServerRow struct {
	PlaceID    int64
	PlaceName  string
	JobID      string
	Playing    int
	MaxPlayers int
	Ping       int
}

// RecentEntry records a previously-launched subplace so it can be reselected
// without re-searching. It deliberately omits any specific server instance
// (JobID) since running instances are ephemeral; only the durable place is
// remembered, and its live servers are re-fetched on selection.
type RecentEntry struct {
	UniverseID   int64
	PlaceID      int64
	GameName     string
	SubplaceName string
	LastUsed     time.Time
}
