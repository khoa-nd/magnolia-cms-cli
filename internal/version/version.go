// Package version holds build-time version info injected via ldflags.
package version

import (
	"fmt"
	"runtime"
)

// These are set at build time via -ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info returns a human-readable version string.
func Info() string {
	return fmt.Sprintf("magcli %s (commit: %s, built: %s, %s/%s)",
		Version, Commit, Date, runtime.GOOS, runtime.GOARCH)
}

// Short returns just the semver string.
func Short() string {
	return Version
}
