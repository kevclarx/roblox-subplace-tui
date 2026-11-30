package robloxapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlacesForUniverse_ConcatenatesPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprint(w, `{"data":[{"id":1,"name":"Root"}],"nextPageCursor":"p2"}`)
		case "p2":
			fmt.Fprint(w, `{"data":[{"id":2,"name":"Subplace A"}],"nextPageCursor":""}`)
		default:
			t.Fatalf("unexpected cursor")
		}
	}))
	defer srv.Close()

	c := NewClient(srv.Client())
	c.placesBaseURL = srv.URL

	places, err := c.PlacesForUniverse(context.Background(), 1)
	if err != nil {
		t.Fatalf("PlacesForUniverse: %v", err)
	}
	if len(places) != 2 || places[0].Name != "Root" || places[1].Name != "Subplace A" {
		t.Fatalf("unexpected places: %+v", places)
	}
}
