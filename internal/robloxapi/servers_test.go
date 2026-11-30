package robloxapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServersForPlace_ConcatenatesPagesAndTreatsAbsentPingAsUnknown(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprint(w, `{"data":[{"id":"a","playing":5,"maxPlayers":10,"ping":40}],"nextPageCursor":"p2"}`)
		case "p2":
			fmt.Fprint(w, `{"data":[{"id":"b","playing":2,"maxPlayers":10}],"nextPageCursor":""}`)
		default:
			t.Fatalf("unexpected cursor %q", r.URL.Query().Get("cursor"))
		}
	}))
	defer srv.Close()

	c := NewClient(srv.Client())
	c.serversBaseURL = srv.URL

	servers, truncated, err := c.ServersForPlace(context.Background(), 123, ServerListOptions{})
	if err != nil {
		t.Fatalf("ServersForPlace: %v", err)
	}
	if truncated {
		t.Fatalf("expected truncated=false")
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers across pages, got %d", len(servers))
	}
	if servers[1].Ping != 0 {
		t.Fatalf("expected absent ping field to decode as 0 (rendered as unknown), got %d", servers[1].Ping)
	}
	if calls != 2 {
		t.Fatalf("expected 2 page requests, got %d", calls)
	}
}

func TestServersForPlace_CapsAtMaxPagesAndReportsTruncated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"x","playing":1,"maxPlayers":10}],"nextPageCursor":"more"}`)
	}))
	defer srv.Close()

	c := NewClient(srv.Client())
	c.serversBaseURL = srv.URL

	servers, truncated, err := c.ServersForPlace(context.Background(), 123, ServerListOptions{MaxPages: 3})
	if err != nil {
		t.Fatalf("ServersForPlace: %v", err)
	}
	if !truncated {
		t.Fatalf("expected truncated=true when MaxPages is hit while more pages remain")
	}
	if len(servers) != 3 {
		t.Fatalf("expected exactly MaxPages(3) pages of 1 row each, got %d", len(servers))
	}
}
