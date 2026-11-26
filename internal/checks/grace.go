package checks

import (
	"context"
	"encoding/json"
	"regexp"
	"time"

	"github.com/nzneit/gofloor/internal/tools"
)

// DateLookup is the time of a module version as the Go command records it (6.2, rule 2), for
// the module whose Go command is g; false when it cannot be read.
type DateLookup func(ctx context.Context, g tools.Go, module, version string) (time.Time, bool)

// GoListDate is the DateLookup of a real run: go list -m -json <module>@<version> in Plain,
// which needs no module and writes nothing in its folder (tried on go1.27.3). The
// Time it prints; false for another exit code than 0, output it cannot read or
// the zero time.
func GoListDate(ctx context.Context, g tools.Go, module, version string) (time.Time, bool) {
	out := g.Plain(ctx, "list", "-m", "-json", module+"@"+version)
	if out.Code != 0 {
		return time.Time{}, false
	}
	var info struct {
		Time time.Time `json:"Time"`
	}
	if err := json.Unmarshal([]byte(out.Stdout), &info); err != nil || info.Time.IsZero() {
		return time.Time{}, false
	}
	return info.Time, true
}

// state is where the grace clock puts one advisory that counts (6.2).
type state int

const (
	pastGrace   state = iota // its grace period is over: a failure
	insideGrace              // a warning, with the day it fails from
	noFix                    // no fixed version: printed, never a failure (6.2, rule 3)
	noDate                   // a fixed version and no publication gofloor can read
)

// judgement is the grace clock's verdict on one advisory: its state; for
// pastGrace and insideGrace, the day it fails from; and the clock line, empty
// when the clock starts at the later of the publication and the fixed
// version's date.
type judgement struct {
	state state
	fails time.Time
	clock string
}

// stableRelease is the form of a fixed version of the standard library that
// names a toolchain whose date can be read: v<x>.<y>.<z>.
var stableRelease = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// judge judges advisory a, which counts, whose osv message gave published, at
// the run's clock now (6.2): no fixed version is noFix; a publication that is
// not an RFC 3339 time, or is the zero time, is noDate. Otherwise the clock
// starts at the later of the publication and the fixed version's date from
// in.Dates, or at the publication alone, with the clock line, when that date
// cannot be read, lies after now, or is not asked: for a fix of the standard
// library that is not v<x>.<y>.<z>. A standard library fix's date is that of
// the toolchain module at v0.0.1-go<x>.<y>.<z>.linux-amd64, the same name on
// every host: the date is the Go release's, not the host's (6.2, rule 2). The
// advisory fails from 00:00 UTC on the UTC day the clock starts plus
// in.Policy.GraceDays days.
func judge(ctx context.Context, in Input, now time.Time, a advisory, published string) judgement {
	if a.fixed == "" {
		return judgement{state: noFix}
	}
	pub, err := time.Parse(time.RFC3339, published)
	if err != nil || pub.IsZero() {
		return judgement{state: noDate}
	}
	start, clock := pub, ""
	since := "  The clock starts at the publication on " + pub.UTC().Format(time.DateOnly) + ": "
	if a.module == "stdlib" && !stableRelease.MatchString(a.fixed) {
		clock = since + "the fix, " + Printable(a.fixed) + ", is not a stable Go release, and gofloor reads no date for it."
	} else {
		module, version, name := a.module, a.fixed, Printable(a.module)+"@"+Printable(a.fixed)
		if a.module == "stdlib" {
			module, version, name = "golang.org/toolchain", "v0.0.1-go"+a.fixed[1:]+".linux-amd64", "go"+Printable(a.fixed[1:])
		}
		fixedAt, ok := in.Dates(ctx, in.Go, module, version)
		switch {
		case !ok:
			clock = since + "the date of " + name + " could not be read."
		case fixedAt.After(now):
			clock = since + "the date of " + name + " lies after this run's clock."
		case fixedAt.After(pub):
			start = fixedAt
		}
	}
	y, m, d := start.UTC().Date()
	fails := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).AddDate(0, 0, in.Policy.GraceDays)
	if now.Before(fails) {
		return judgement{state: insideGrace, fails: fails, clock: clock}
	}
	return judgement{state: pastGrace, fails: fails, clock: clock}
}
