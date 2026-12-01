// Package version exposes the release version, written to VERSION by semantic-release.
package version

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var raw string

// Version is the release version of this build.
var Version = strings.TrimSpace(raw)

// Tool is the name and version reports carry.
func Tool() string { return "open-door/" + Version }

// UserAgent is sent with every request, so site owners can see who fetched what.
func UserAgent() string {
	return "OpenDoor/" + Version + " (+https://github.com/issamYahiaoui/ai-crawl-readiness)"
}
