package domain

import "context"

// GameSource resolves a partial name query into candidate games. The v1
// implementation is backed by Roblox's omni-search API; a later
// cookie-authenticated favorites source can implement the same interface
// and plug into the same picker screen without any UI changes.
type GameSource interface {
	Search(ctx context.Context, query string) ([]GameSummary, error)
}
