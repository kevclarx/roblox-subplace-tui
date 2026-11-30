package recents

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

func TestLoad_MissingFileReturnsEmptyNotError(t *testing.T) {
	s := newStoreAt(filepath.Join(t.TempDir(), "recents.json"))

	entries, err := s.Load()
	if err != nil {
		t.Fatalf("Load on missing file: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected empty slice, got %+v", entries)
	}
}

func TestAdd_UpsertsByPlaceIDAndMovesToFront(t *testing.T) {
	s := newStoreAt(filepath.Join(t.TempDir(), "recents.json"))

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := s.Add(domain.RecentEntry{PlaceID: 1, GameName: "A", SubplaceName: "A-root", LastUsed: base}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Add(domain.RecentEntry{PlaceID: 2, GameName: "B", SubplaceName: "B-root", LastUsed: base.Add(time.Minute)}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	// Re-select place 1 later: should move to front, not duplicate.
	if err := s.Add(domain.RecentEntry{PlaceID: 1, GameName: "A", SubplaceName: "A-root", LastUsed: base.Add(2 * time.Minute)}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	entries, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries (no duplicate), got %d: %+v", len(entries), entries)
	}
	if entries[0].PlaceID != 1 {
		t.Fatalf("expected re-selected place 1 at front, got %+v", entries[0])
	}
}

func TestAdd_EvictsOldestBeyondMaxEntries(t *testing.T) {
	s := newStoreAt(filepath.Join(t.TempDir(), "recents.json"))

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < MaxEntries+3; i++ {
		e := domain.RecentEntry{
			PlaceID:  int64(i),
			GameName: "Game",
			LastUsed: base.Add(time.Duration(i) * time.Minute),
		}
		if err := s.Add(e); err != nil {
			t.Fatalf("Add(%d): %v", i, err)
		}
	}

	entries, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(entries) != MaxEntries {
		t.Fatalf("expected exactly %d entries after eviction, got %d", MaxEntries, len(entries))
	}
	if entries[0].PlaceID != int64(MaxEntries+2) {
		t.Fatalf("expected most-recently-added place at front, got %+v", entries[0])
	}
	oldestKept := entries[len(entries)-1].PlaceID
	if oldestKept != 3 {
		t.Fatalf("expected the 3 oldest entries evicted, oldest kept place should be 3, got %d", oldestKept)
	}
}

func TestLoadAddRoundTrip_SurvivesReopeningStoreAtSamePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recents.json")

	s1 := newStoreAt(path)
	if err := s1.Add(domain.RecentEntry{PlaceID: 42, GameName: "Slap Battles", SubplaceName: "Arena", LastUsed: time.Now()}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	s2 := newStoreAt(path)
	entries, err := s2.Load()
	if err != nil {
		t.Fatalf("Load on reopened store: %v", err)
	}
	if len(entries) != 1 || entries[0].PlaceID != 42 {
		t.Fatalf("expected the entry to survive reopening the store, got %+v", entries)
	}
}
