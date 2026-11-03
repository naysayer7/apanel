// Package version holds the version of the build, set by the release build:
//
//	go build -ldflags "-X apanel/internal/version.Version=v1.2.3"
package version

// Development builds have no version and can't update themselves
const Dev = "dev"

var Version = Dev
