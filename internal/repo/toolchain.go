package repo

import (
	goversion "go/version"
	"slices"
	"strconv"
	"strings"
)

// Choice is the toolchain gofloor sets for one module, such as "go1.27.3", or
// why it refuses the module. Refusals are full sentences, those of the first
// kind first; Toolchain is empty when there are any. Note is the summary
// line's text for a refused module.
type Choice struct {
	Toolchain string
	Refusals  []string
	Note      string
}

// ChooseToolchain returns the newer of the toolchain line and the go line,
// "go 1.N" meaning go1.N.0 (8, mechanic 2), unless the module is refused: for a
// release not in supported (first kind), or for a toolchain line older than
// the go line or reading "default" (second kind). Never runs the Go command.
// The refusals hold the lines' values as the file gives them, and the caller
// escapes them.
func ChooseToolchain(gm GoMod, supported []string) Choice {
	tail := " Supported releases: " + strings.Join(supported, ", ") + "."
	var first, second []string // the refusals of the first and of the second kind

	goV, goOK := parseGoLine(gm.Go)
	switch {
	case gm.Go == "":
		first = append(first, "go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with."+tail)
	case !goOK:
		first = append(first, "The go line reads "+gm.Go+", which is not a release this gofloor version was proven with."+tail)
	case !slices.Contains(supported, goV.release()):
		first = append(first, "The go line names Go "+goV.release()+", a release this gofloor version was not proven with."+tail)
	}

	chosen := goV
	switch tc := gm.Toolchain; tc {
	case "":
	case "default":
		// With the go line missing or in a form gofloor does not read, there is
		// no version to name as the least toolchain, so only removal is asked.
		if goOK {
			second = append(second, "The toolchain line reads default. For this repository's owners: remove it, or write toolchain "+goV.String()+" or later.")
		} else {
			second = append(second, "The toolchain line reads default. For this repository's owners: remove it.")
		}
	default:
		tcV, ok := parseToolchainLine(tc)
		judgeRelease := func() {
			if !slices.Contains(supported, tcV.release()) {
				first = append(first, "The toolchain "+tc+" is of Go "+tcV.release()+", a release this gofloor version was not proven with."+tail)
			}
		}
		switch {
		case !ok:
			first = append(first, "The toolchain line reads "+tc+", which is not a toolchain this gofloor version was proven with."+tail)
		case !goOK:
			// With the go line missing or in a form gofloor does not read, the
			// toolchain line cannot be judged older than it; its release is judged.
			judgeRelease()
		case tcV.older(goV):
			second = append(second, "The toolchain line "+tc+" is older than the go line "+gm.Go+". For this repository's owners: remove the toolchain line, or raise it to "+goV.String()+" or later.")
		case goV.older(tcV):
			chosen = tcV
			// A toolchain of the go line's own release was judged with the go line.
			if tcV.minor != goV.minor {
				judgeRelease()
			}
		}
	}

	switch {
	case len(first) > 0:
		return Choice{Refusals: append(first, second...), Note: "Go release not supported"}
	case len(second) > 0:
		return Choice{Refusals: second, Note: "toolchain line refused"}
	}
	return Choice{Toolchain: chosen.String()}
}

// ToolchainOf returns the toolchain a Go version of the form 1.N or 1.N.P
// names, as gofloor reads a go line (8, mechanic 2): "1.26" is "go1.26.0",
// "1.27.3" is "go1.27.3"; false for any other form.
func ToolchainOf(v string) (string, bool) {
	ver, ok := parseGoLine(v)
	if !ok {
		return "", false
	}
	return ver.String(), true
}

// LaterToolchain returns the later of two toolchains of the form go1.N.P, a
// when they are equal; false when either has another form.
func LaterToolchain(a, b string) (string, bool) {
	va, okA := parseToolchainLine(a)
	vb, okB := parseToolchainLine(b)
	switch {
	case !okA || !okB:
		return "", false
	case va.older(vb):
		return b, true
	}
	return a, true
}

// OlderRelease reports whether built, the version of the Go that built a
// program as runtime.Version gives it, is of an older Go release than
// toolchain; a patch does not count. built counts up to its first space, tab or
// hyphen, as the Go command reads it. A built that names no release is older
// than any; an empty one is not.
func OlderRelease(built, toolchain string) bool {
	if i := strings.IndexAny(built, " \t-"); i >= 0 {
		built = built[:i]
	}
	return built != "" && goversion.Compare(goversion.Lang(built), goversion.Lang(toolchain)) < 0
}

// version is a Go 1 toolchain version go1.<minor>.<patch>.
type version struct{ minor, patch int }

// String returns v as a toolchain name, such as "go1.27.0".
func (v version) String() string {
	return "go1." + strconv.Itoa(v.minor) + "." + strconv.Itoa(v.patch)
}

// release returns v's release, such as "1.27".
func (v version) release() string {
	return "1." + strconv.Itoa(v.minor)
}

// older reports whether v is older than w.
func (v version) older(w version) bool {
	return v.minor < w.minor || v.minor == w.minor && v.patch < w.patch
}

// parseGoLine reads a go line of the form 1.N or 1.N.P, a missing patch
// number meaning 0; false for any other form.
func parseGoLine(s string) (version, bool) {
	parts := strings.Split(s, ".")
	if len(parts) == 2 {
		parts = append(parts, "0")
	}
	return parseParts(parts)
}

// parseToolchainLine reads a toolchain line of the form go1.N.P; false for any
// other form.
func parseToolchainLine(s string) (version, bool) {
	rest, ok := strings.CutPrefix(s, "go")
	if !ok {
		return version{}, false
	}
	return parseParts(strings.Split(rest, "."))
}

// parseParts reads the three numbers of 1.N.P, each written in decimal digits
// without a leading zero, as the Go command writes them.
func parseParts(parts []string) (version, bool) {
	if len(parts) != 3 || parts[0] != "1" {
		return version{}, false
	}
	var n [2]int
	for i, p := range parts[1:] {
		if p == "" || len(p) > 1 && p[0] == '0' || strings.Trim(p, "0123456789") != "" {
			return version{}, false
		}
		v, err := strconv.Atoi(p)
		if err != nil {
			return version{}, false
		}
		n[i] = v
	}
	return version{minor: n[0], patch: n[1]}, true
}
