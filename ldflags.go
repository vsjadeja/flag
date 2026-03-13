package flag

// Revision is the VCS revision associated with this build.
// git rev-parse --short HEAD 2>/dev/null || echo unknown
func Revision() string { return revision }

// Branch is the VCS branch associated with this build.
// git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown
func Branch() string { return branch }

// Version is the version associated with this build.
// git describe --tags --abbrev=0 --dirty 2>/dev/null || echo unknown
func Version() string { return version }

// BuildTime is the date and time this build was created. In ISO 8601 format.
// date '+%FT%T%:z'
func BuildTime() string { return buildTime }

var (
	revision  = `unknown`
	branch    = `unknown`
	version   = `unknown`
	buildTime = `unknown`
)
