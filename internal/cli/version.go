package cli

import (
	"fmt"
	"runtime/debug"
)

// forkVersion is this fork's own version. buildVersion can override it at
// build time with -ldflags "-X github.com/bioodev/ddg-cli/internal/cli.buildVersion=v1.0.0".
const forkVersion = "v0.7.0"

var buildVersion string

func version() string {
	v := buildVersion
	if v == "" {
		v = forkVersion
	}

	// Append the short git revision so a locally built binary is traceable.
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && len(setting.Value) >= 7 {
				return fmt.Sprintf("%s+%s", v, setting.Value[:7])
			}
		}
	}

	return v
}
