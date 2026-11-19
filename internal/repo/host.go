package repo

import "runtime"

// Platform is a system and an architecture as Go spells them; String gives
// "linux/amd64".
type Platform struct {
	OS, Arch string
}

// String returns p as OS/Arch, such as "linux/amd64".
func (p Platform) String() string {
	return p.OS + "/" + p.Arch
}

// Target is the one target that build, lint and vulnerabilities analyse (5,
// rule 5).
var Target = Platform{OS: "linux", Arch: "amd64"}

// Host returns the platform this gofloor binary runs on, which is the host.
func Host() Platform {
	return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
}
