package launcher

import (
	"strings"
	"testing"
)

func TestBuildLaunchCommand_UsesRundll32NotShell(t *testing.T) {
	name, args := buildLaunchCommand(123, "abc-def")

	if name != "rundll32" {
		t.Fatalf("expected rundll32 (not a shell, so it never re-interprets '&'), got %q", name)
	}
	if len(args) != 2 {
		t.Fatalf("expected 2 args, got %+v", args)
	}
	if !strings.Contains(args[1], "placeId=123") || !strings.Contains(args[1], "gameInstanceId=abc-def") {
		t.Fatalf("unexpected uri arg: %q", args[1])
	}
	if !strings.Contains(args[1], "&") {
		t.Fatalf("expected the uri to contain the literal '&' between query params: %q", args[1])
	}
}

func TestLaunch_RejectsSuspiciousJobID(t *testing.T) {
	if err := Launch(123, "not-a-guid; rm -rf /"); err == nil {
		t.Fatalf("expected Launch to reject a non-GUID-shaped job id before ever building a command")
	}
}
