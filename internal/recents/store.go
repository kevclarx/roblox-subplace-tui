// Package recents persists the subplaces a user has previously launched so
// they can be reselected from the app's home screen without re-searching.
package recents

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/kevclarx/roblox-subplace-tui/internal/domain"
)

// MaxEntries caps how many recent subplaces are kept; oldest beyond this
// are evicted on Add.
const MaxEntries = 10

const appDirName = "roblox-subplace-tui"
const fileName = "recents.json"

// Store reads/writes the Recents list as a JSON file under the user's
// config directory (e.g. %AppData%\roblox-subplace-tui\recents.json on
// Windows, via os.UserConfigDir()).
type Store struct {
	path string
}

// NewStore resolves the Recents file path and ensures its parent directory
// exists.
func NewStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return newStoreAt(filepath.Join(dir, fileName)), nil
}

// newStoreAt is the test seam: it builds a Store pointed at an arbitrary
// path instead of the real OS config directory.
func newStoreAt(path string) *Store {
	return &Store{path: path}
}

// Load returns the saved entries, most-recently-used first. A missing file
// is not an error — it simply means there are no Recents yet.
func (s *Store) Load() ([]domain.RecentEntry, error) {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var entries []domain.RecentEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	sortMostRecentFirst(entries)
	return entries, nil
}

// Add upserts an entry by PlaceID (moving it to the front with an updated
// LastUsed rather than duplicating it), then caps the list at MaxEntries,
// evicting the oldest. The write is atomic (temp file + rename) so a crash
// mid-write can't corrupt the file.
func (s *Store) Add(e domain.RecentEntry) error {
	entries, err := s.Load()
	if err != nil {
		return err
	}

	filtered := entries[:0:0]
	for _, existing := range entries {
		if existing.PlaceID != e.PlaceID {
			filtered = append(filtered, existing)
		}
	}
	filtered = append(filtered, e)
	sortMostRecentFirst(filtered)

	if len(filtered) > MaxEntries {
		filtered = filtered[:MaxEntries]
	}

	return s.save(filtered)
}

func (s *Store) save(entries []domain.RecentEntry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func sortMostRecentFirst(entries []domain.RecentEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].LastUsed.After(entries[j].LastUsed)
	})
}
