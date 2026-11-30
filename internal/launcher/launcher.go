// Package launcher opens the Roblox client at a specific server instance
// via its roblox:// deep link, and best-effort checks whether the client
// appears to be installed.
package launcher

import (
	"fmt"
	"os/exec"
	"regexp"
)

var jobIDPattern = regexp.MustCompile(`^[0-9a-fA-F-]+$`)

// Launch opens the Roblox client at the given place/server via the
// roblox:// deep link. This is fire-and-forget: a nil error only means the
// OS-level process was started, not that Roblox actually joined that
// server — that can't be detected from here. Callers should still show a
// static "if nothing happened..." hint regardless of the outcome.
func Launch(placeID int64, jobID string) error {
	if !jobIDPattern.MatchString(jobID) {
		return fmt.Errorf("launch: refusing to launch with unexpected job id format %q", jobID)
	}

	name, args := buildLaunchCommand(placeID, jobID)
	return exec.Command(name, args...).Start()
}

// buildLaunchCommand builds the OS command used to open the roblox://
// deep link. It deliberately does not use "cmd /c start": the URI always
// contains a literal "&" (placeId=X&gameInstanceId=Y), and cmd.exe
// re-parses its own command line as shell syntax where "&" is a command
// separator — Go's Windows argument escaping does not quote for that
// character, so "cmd /c start" can silently misinterpret the URI.
// rundll32 is not a shell, so it never re-interprets the URI.
func buildLaunchCommand(placeID int64, jobID string) (string, []string) {
	uri := fmt.Sprintf("roblox://experiences/start?placeId=%d&gameInstanceId=%s", placeID, jobID)
	return "rundll32", []string{"url.dll,FileProtocolHandler", uri}
}
