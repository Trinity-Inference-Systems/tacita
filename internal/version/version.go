// Package version holds the build version (set with -ldflags -X).
package version

// Version is stamped by the build scripts as <VERSION file>+<short commit>
// via -X .../internal/version.Version; plain `go build` leaves "dev".
var Version = "dev"
