//go:build !windows

package launcher

// IsRobloxInstalled always reports "installed" on non-Windows platforms.
// The check is only meaningful on the Windows host where the Roblox client
// and its registry key actually live; this keeps the preflight a no-op
// elsewhere (e.g. inside the Linux devcontainer) rather than ever blocking.
func IsRobloxInstalled() (bool, error) {
	return true, nil
}
