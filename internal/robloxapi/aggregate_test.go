package robloxapi

import (
	"testing"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

func TestSortByPlayerCountAsc_StableOnTies(t *testing.T) {
	rows := []domain.FlatServerRow{
		{JobID: "a", Playing: 5},
		{JobID: "b", Playing: 2},
		{JobID: "c", Playing: 2},
		{JobID: "d", Playing: 9},
	}
	SortByPlayerCountAsc(rows)

	got := []string{rows[0].JobID, rows[1].JobID, rows[2].JobID, rows[3].JobID}
	want := []string{"b", "c", "a", "d"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected stable ascending order %v, got %v", want, got)
		}
	}
}
