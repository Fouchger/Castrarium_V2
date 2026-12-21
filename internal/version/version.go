// Package version holds the build's version strings. Release builds can set
// them with -ldflags "-X .../internal/version.Version=... -X ...CommitTag=...".
// No versioning policy has been decided yet, so the default is a placeholder.
package version

var (
	Version   = "0.0.0-dev"
	CommitTag = "local"
)
