//go:build windows

package launcher

import "golang.org/x/sys/windows/registry"

// IsRobloxInstalled is a best-effort check for the roblox-player URI
// handler. (false, nil) means the check succeeded and the handler is
// absent. (false, err) means the check itself failed for an unrelated
// reason — callers must treat that as "unknown", never as "not installed",
// and must never block launching on it.
func IsRobloxInstalled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\roblox-player\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, err
	}
	defer k.Close()
	return true, nil
}
