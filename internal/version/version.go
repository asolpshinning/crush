package version

import "runtime/debug"

// Build-time parameters set via -ldflags

var Version = "dev"

// A user may install sage using `go install sage@latest`.
// without -ldflags, in which case the version above is unset. As a workaround
// we use the embedded build version that *is* set when using `go install` (and
// is only set for `go install` and not for `go build`).
func init() {
	// If Version was set via ldflags (not the default), keep it
	if Version != "dev" {
		return
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		// < go v1.18
		return
	}
	mainVersion := info.Main.Version
	if mainVersion == "" {
		// no version info available
		return
	}
	if mainVersion == "(devel)" {
		// development build - show as dev build with commit info if available
		Version = "dev"
		// Look for VCS revision info
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && len(setting.Value) >= 7 {
				Version = "dev-" + setting.Value[:7]
				break
			}
		}
		return
	}
	// bin built using `go install`
	Version = mainVersion
}
