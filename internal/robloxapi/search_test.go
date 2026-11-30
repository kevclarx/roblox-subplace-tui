package robloxapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearch_FiltersNonGameResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"searchResults": [
				{
					"contentGroupType": "Game",
					"contents": [
						{"universeId": 245662005, "rootPlaceId": 606849621, "name": "Jailbreak", "playerCount": 1250},
						{"name": "Some non-game chip with no ids"}
					]
				}
			]
		}`)
	}))
	defer srv.Close()

	c := NewClient(srv.Client())
	c.searchBaseURL = srv.URL

	games, err := c.Search(context.Background(), "jailbreak")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(games) != 1 {
		t.Fatalf("expected 1 filtered game, got %d: %+v", len(games), games)
	}
	if games[0].Name != "Jailbreak" || games[0].UniverseID != 245662005 || games[0].RootPlaceID != 606849621 {
		t.Fatalf("unexpected game mapping: %+v", games[0])
	}
}
