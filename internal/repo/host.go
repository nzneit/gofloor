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

// RaceSupported reports true when Go's race detector runs on p, as go1.27.3's
// internal/platform.RaceDetectorSupported judges it.
func RaceSupported(p Platform) bool {
	switch p.OS {
	case "linux":
		switch p.Arch {
		case "amd64", "arm64", "loong64", "ppc64le", "riscv64", "s390x":
			return true
		}
		return false
	case "darwin":
		return p.Arch == "amd64" || p.Arch == "arm64"
	case "freebsd", "netbsd", "windows":
		return p.Arch == "amd64"
	}
	return false
}

// RaceNeedsCgo reports true when the race detector on p needs cgo, which is
// everywhere but darwin (go1.27.3's cmd/go/internal/work/init.go).
func RaceNeedsCgo(p Platform) bool {
	return p.OS != "darwin"
}
