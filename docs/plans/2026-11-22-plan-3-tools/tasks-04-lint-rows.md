# Tasks 12 and 13: the other 29 lint rows and their fixtures

Read `README.md` first, and its table "The rows". Spec: 9.1 to 9.3; 9.5. Trials: H7a and H7b
whole; H3, section 5. Rulings G21, G51, G52.

Every row is proven by `TestRowProofs` as it stands: proof 1 runs the row's fixture with every row
on and wants exit code 1, the row's heading, `Why:` and `Fix:` lines and each `expect` text; proof 2
runs it with the row switched off and wants `Result: PASS` and an `ok` or `gap` line for every other
row's check. Each fixture below gave exactly one finding, from its own rule, with all 32 candidates
on, and none without that rule, under go1.27.3 and go1.26.0 (H7a, section 2; H7b, "The answer in
one table"). The rows go into `ledger.json` in the order of the table of 9.5, then its list of rules
with no finding, as "The rows" gives them; the existing rows keep their places.

### Task 12: The rows of H7a

**Files:**
- Modify: `internal/ledger/ledger.json`, `internal/ledger/ledger_test.go`
- Create: `testdata/fixtures/<rule>/` for `errchkjson`, `errorlint`, `nilerr`, `nilnesserr`,
  `forcetypeassert`, `exhaustive`, `musttag`, `noctx`, `bodyclose`, `makezero`, `recvcheck`,
  `reassign`, `durationcheck`, `gocheckcompilerdirectives`, `copyloopvar`
- Test: `internal/suppress/judge_test.go`

**Interfaces:**
- Consumes: Task 11's rows and harness; Task 7's `floor` helper.
- Produces: nothing new; 15 rows of `ledger.json`.

The rows (from "The rows"). Insert each row at its place in the README's table "The rows", not in
the order of this block.

```json
{
      "rule": "errchkjson",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "the error of json.Marshal is thrown away with _",
      "reason": "Marshal fails on values it cannot encode, and the caller then sends empty or partial output.",
      "fix": "check the error that json.Marshal returns, or suppress with //nolint:errchkjson // <reason>",
      "fixture": "testdata/fixtures/errchkjson",
      "expect": [
        "errchkjson.go:7:10  Error return value of `encoding/json.Marshal` is not checked"
      ]
    },
{
      "rule": "errorlint",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an error is formatted with %v, or compared with == or a type assertion, instead of being wrapped or matched",
      "reason": "errors.Is and errors.As cannot see a cause that %v flattened, and == fails on a wrapped error.",
      "fix": "format the error with %w; compare with errors.Is and convert with errors.As",
      "fixture": "testdata/fixtures/errorlint",
      "expect": [
        "errorlint.go:12:47  non-wrapping format verb for fmt.Errorf. Use `%w` to format errors"
      ]
    },
{
      "rule": "nilerr",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a function checks that err is not nil and then returns a nil error",
      "reason": "the caller sees success and carries on with an empty result.",
      "fix": "return the error (wrap it with fmt.Errorf and %w to add context), or suppress with //nolint:nilerr // <reason>",
      "silencers": [
        "^//[\\s\\v\\x{85}\\p{Z}]*lint:ignore ([^ ]*,)?nilerr(,[^ ]*)? .*[^\\s\\v\\x{85}\\p{Z}]"
      ],
      "fixture": "testdata/fixtures/nilerr",
      "expect": [
        "nilerr.go:9:3  error is not nil (line 7) but it returns nil"
      ]
    },
{
      "rule": "nilnesserr",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "after checking one error, the code returns another error variable that is nil there",
      "reason": "the caller sees success although the call failed.",
      "fix": "return the error that the if statement just checked",
      "fixture": "testdata/fixtures/nilnesserr",
      "expect": [
        "nilnesserr.go:16:3  return a nil value error after check error"
      ]
    },
{
      "rule": "forcetypeassert",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a type assertion has no \", ok\" check",
      "reason": "a value of another type makes the program panic at run time.",
      "fix": "write v, ok := x.(T) and handle the case where ok is false",
      "fixture": "testdata/fixtures/forcetypeassert",
      "expect": [
        "forcetypeassert.go:5:2  type assertion must be checked"
      ]
    },
{
      "rule": "exhaustive",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a switch on an enum type leaves out some of its constants and has no default case",
      "reason": "a missed or newly added value falls through the switch silently.",
      "fix": "add a case for each constant the message names, or a default case",
      "settings": {
        "default-signifies-exhaustive": true
      },
      "silencers": [
        "^//exhaustive:ignore[\\s\\v\\x{85}\\p{Z}]*$"
      ],
      "fixture": "testdata/fixtures/exhaustive",
      "expect": [
        "exhaustive.go:15:2  missing cases in expression switch: Failed"
      ]
    },
{
      "rule": "musttag",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a struct that is encoded or decoded as JSON or XML has exported fields without tags",
      "reason": "the wire names then follow the Go field names, so renaming a field silently changes the format.",
      "fix": "add a json:\"<name>\" tag (or xml:\"<name>\") to every exported field of the struct passed at this line",
      "fixture": "testdata/fixtures/musttag",
      "expect": [
        "musttag.go:13:22  the given struct should be annotated with the `json` tag"
      ]
    },
{
      "rule": "noctx",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an HTTP request, a dial, a lookup or a command is started without a context",
      "reason": "it cannot be cancelled and has no deadline, so it can hang without end.",
      "fix": "use the function that the message names and pass it the caller's context.Context",
      "fixture": "testdata/fixtures/noctx",
      "expect": [
        "noctx.go:7:24  net/http.NewRequest must not be called. use net/http.NewRequestWithContext"
      ]
    },
{
      "rule": "bodyclose",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an HTTP response body is never closed",
      "reason": "the connection leaks and is not reused.",
      "fix": "right after the error check, add defer func() { _ = resp.Body.Close() }()",
      "silencers": [
        "^//[\\s\\v\\x{85}\\p{Z}]*bodyclose:handled[\\s\\v\\x{85}\\p{Z}]*$"
      ],
      "fixture": "testdata/fixtures/bodyclose",
      "expect": [
        "bodyclose.go:7:19  response body must be closed"
      ]
    },
{
      "rule": "makezero",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a slice is made with a length and then appended to",
      "reason": "the result starts with that many zero values before the appended ones.",
      "fix": "make it with length 0 and a capacity, make([]T, 0, n), or assign by index instead of append",
      "silencers": [
        "^(//|/\\*)\\s*nozero\\b"
      ],
      "fixture": "testdata/fixtures/makezero",
      "expect": [
        "makezero.go:7:9  append to slice `out` with non-zero initialized length"
      ]
    },
{
      "rule": "recvcheck",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "one type mixes pointer and value receivers",
      "reason": "a value-receiver method works on a copy, so callers can read or change a stale value.",
      "fix": "give every method of the type the same receiver kind, usually a pointer: func (c *T)",
      "fixture": "testdata/fixtures/recvcheck",
      "expect": [
        "recvcheck.go:4:6  the methods of \"Counter\" use pointer receiver and non-pointer receiver."
      ]
    },
{
      "rule": "reassign",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "code assigns a new value to an error variable of another package",
      "reason": "every errors.Is check against that variable, in all packages, then changes meaning.",
      "fix": "declare your own error variable in your package and leave the other package's variable alone",
      "fixture": "testdata/fixtures/reassign",
      "expect": [
        "reassign.go:9:2  reassigning variable ErrNotExist in other package os"
      ]
    },
{
      "rule": "durationcheck",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "two time.Duration values are multiplied",
      "reason": "the result is the wait times a billion or more, not the wait that was meant.",
      "fix": "multiply a plain number by the unit, time.Duration(n) * time.Second, or use the Duration as it is",
      "fixture": "testdata/fixtures/durationcheck",
      "expect": [
        "durationcheck.go:7:13  Multiplication of durations: `seconds * time.Second`"
      ]
    },
{
      "rule": "gocheckcompilerdirectives",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a //go: directive is misspelled or has a space before go:",
      "reason": "the compiler and go generate ignore it without an error, so it silently does nothing.",
      "fix": "write the directive as //go:<name> with no space, spelled as in the Go documentation",
      "fixture": "testdata/fixtures/gocheckcompilerdirectives",
      "expect": [
        "gocheckcompilerdirectives.go:12:1  compiler directive unrecognized: //go:genrate"
      ]
    },
{
      "rule": "copyloopvar",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a loop variable is copied with x := x",
      "reason": "since Go 1.22 each iteration has its own variable, so the copy is dead code that suggests a bug that is not there.",
      "fix": "delete the line x := x",
      "fixture": "testdata/fixtures/copyloopvar",
      "expect": [
        "copyloopvar.go:8:3  The copy of the 'for' variable \"name\" can be deleted (Go 1.22+)"
      ]
    }
```

Two expected texts are kept short on purpose (G52): `errchkjson`'s stops before `: unsafe type`,
since the type's name comes from the toolchain's type printer (H7a, 1.2 and fact 5); `nilerr`'s holds
`(line 7)`, a line of its fixture, so the text changes when the fixture's lines move (H7a, 1.4).

The fixtures, byte for byte from H7a's folder `fixtures/<rule>/`:

`testdata/fixtures/errchkjson/errchkjson.go`:

```go
package errchkjson

import "encoding/json"

// Encode returns v as JSON.
func Encode(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
```

`testdata/fixtures/errchkjson/go.mod`:

```
module example.com/errchkjson

go 1.26.0
```

`testdata/fixtures/errorlint/errorlint.go`:

```go
package errorlint

import (
	"fmt"
	"os"
)

// Load reads the file at path.
func Load(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %v", path, err)
	}
	return b, nil
}
```

`testdata/fixtures/errorlint/go.mod`:

```
module example.com/errorlint

go 1.26.0
```

`testdata/fixtures/nilerr/go.mod`:

```
module example.com/nilerr

go 1.26.0
```

`testdata/fixtures/nilerr/nilerr.go`:

```go
package nilerr

import "os"

// Load reads the file at path.
func Load(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	return b, nil
}
```

`testdata/fixtures/nilnesserr/go.mod`:

```
module example.com/nilnesserr

go 1.26.0
```

`testdata/fixtures/nilnesserr/nilnesserr.go`:

```go
package nilnesserr

import (
	"os"
	"strconv"
)

// ReadPort reads a port number from the file at path.
func ReadPort(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	port, perr := strconv.Atoi(string(b))
	if perr != nil {
		return 0, err
	}
	return port, nil
}
```

`testdata/fixtures/forcetypeassert/forcetypeassert.go`:

```go
package forcetypeassert

// Name returns the "name" field of a decoded JSON object.
func Name(obj map[string]any) string {
	name := obj["name"].(string)
	return name
}
```

`testdata/fixtures/forcetypeassert/go.mod`:

```
module example.com/forcetypeassert

go 1.26.0
```

`testdata/fixtures/exhaustive/exhaustive.go`:

```go
package exhaustive

// State is the state of a job.
type State int

// The states of a job.
const (
	Pending State = iota
	Running
	Failed
)

// Label returns a label for s.
func Label(s State) string {
	switch s {
	case Pending:
		return "pending"
	case Running:
		return "running"
	}
	return ""
}
```

`testdata/fixtures/exhaustive/go.mod`:

```
module example.com/exhaustive

go 1.26.0
```

`testdata/fixtures/musttag/go.mod`:

```
module example.com/musttag

go 1.26.0
```

`testdata/fixtures/musttag/musttag.go`:

```go
package musttag

import "encoding/json"

// User is a user of the service.
type User struct {
	ID    int
	Email string
}

// Encode returns u as JSON.
func Encode(u User) ([]byte, error) {
	return json.Marshal(u)
}
```

`testdata/fixtures/noctx/go.mod`:

```
module example.com/noctx

go 1.26.0
```

`testdata/fixtures/noctx/noctx.go`:

```go
package noctx

import "net/http"

// NewPing builds a request for the health endpoint at url.
func NewPing(url string) (*http.Request, error) {
	return http.NewRequest(http.MethodGet, url, nil)
}
```

`testdata/fixtures/bodyclose/bodyclose.go`:

```go
package bodyclose

import "net/http"

// Status sends req and returns the response's status code.
func Status(c *http.Client, req *http.Request) (int, error) {
	resp, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, nil
}
```

`testdata/fixtures/bodyclose/go.mod`:

```
module example.com/bodyclose

go 1.26.0
```

`testdata/fixtures/makezero/go.mod`:

```
module example.com/makezero

go 1.26.0
```

`testdata/fixtures/makezero/makezero.go`:

```go
package makezero

// Double returns each element of xs times two.
func Double(xs []int) []int {
	out := make([]int, len(xs))
	for _, x := range xs {
		out = append(out, x*2)
	}
	return out
}
```

`testdata/fixtures/recvcheck/go.mod`:

```
module example.com/recvcheck

go 1.26.0
```

`testdata/fixtures/recvcheck/recvcheck.go`:

```go
package recvcheck

// Counter counts events.
type Counter struct {
	n int
}

// Inc adds one to the count.
func (c *Counter) Inc() {
	c.n++
}

// Value returns the count.
func (c Counter) Value() int {
	return c.n
}
```

`testdata/fixtures/reassign/go.mod`:

```
module example.com/reassign

go 1.26.0
```

`testdata/fixtures/reassign/reassign.go`:

```go
package reassign

import (
	"errors"
	"os"
)

func init() {
	os.ErrNotExist = errors.New("file not found")
}
```

`testdata/fixtures/durationcheck/durationcheck.go`:

```go
package durationcheck

import "time"

// Backoff waits for the given number of seconds.
func Backoff(seconds time.Duration) {
	time.Sleep(seconds * time.Second)
}
```

`testdata/fixtures/durationcheck/go.mod`:

```
module example.com/durationcheck

go 1.26.0
```

`testdata/fixtures/gocheckcompilerdirectives/go.mod`:

```
module example.com/gocheckcompilerdirectives

go 1.26.0
```

`testdata/fixtures/gocheckcompilerdirectives/gocheckcompilerdirectives.go`:

```go
package gocheckcompilerdirectives

// Color is a display color.
type Color int

// The colors.
const (
	Red Color = iota
	Green
)

//go:genrate stringer -type=Color
```

`testdata/fixtures/copyloopvar/copyloopvar.go`:

```go
package copyloopvar

// Greeters returns one function for each name.
func Greeters(names []string) []func() string {
	var fns []func() string
	for _, name := range names {
		greeting := "hello, "
		name := name
		fns = append(fns, func() string { return greeting + name })
	}
	return fns
}
```

`testdata/fixtures/copyloopvar/go.mod`:

```
module example.com/copyloopvar

go 1.26.0
```

- [ ] **Step 1: Write the failing tests**

`internal/ledger/ledger_test.go`: `TestEmbeddedParses`' rules are those of "The rows" up to this
task, in its order, between `build` and `test`.

`internal/suppress/judge_test.go`:

```go
// TestTheEmbeddedSilencers: the patterns the judge's tests use are those of the embedded rows.
func TestTheEmbeddedSilencers(t *testing.T) {
	l := ledger.Embedded()
	test := floor("exhaustive", "nilerr", "bodyclose", "makezero")
	for _, r := range test.Rows {
		row, ok := l.Row(r.Rule)
		if !ok || !slices.Equal(row.Silencers, r.Silencers) {
			t.Errorf("row %s: embedded %q, the tests' %q", r.Rule, row.Silencers, r.Silencers)
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/ledger/ ./internal/suppress/`
Expected: FAIL: the rows are missing.

- [ ] **Step 3: Add the rows and the fixtures**

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing (the
fixtures are under `testdata`); `go vet ./...` is clean. `TestRowProofs` runs 30 more whole runs.
When a row's proof fails, compare its output with the trial's words for that rule before changing
anything; a difference is a Y item for the controller, never a silent edit of an expected text.

- [ ] **Step 5: Commit**

Message file: `Add the fifteen lint rows of the first half, each with the fixture it alone rejects`,
a blank line, then `Error surface: none added.`

```
git add internal/ledger/ledger.json internal/ledger/ledger_test.go internal/suppress/judge_test.go testdata/fixtures
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 13: The rows of H7b, and the configuration of the embedded ledger

**Files:**
- Modify: `internal/ledger/ledger.json`, `internal/ledger/ledger_test.go`
- Create: `testdata/fixtures/<rule>/` for `staticcheck`, `unused`, `ineffassign`, `wastedassign`,
  `unparam`, `unconvert`, `predeclared`, `modernize`, `gocritic`, `thelper`, `usetesting`,
  `dupword`, `misspell`, `goimports`
- Create: `internal/checks/testdata/lint-config.json`
- Test: `internal/checks/lintconfig_test.go`, `internal/suppress/judge_test.go`,
  `cmd/floor/lint_test.go`

**Interfaces:**
- Consumes: Tasks 9 and 12.
- Produces: nothing new; 14 rows of `ledger.json`.

The rows. Insert each row at its place in the README's table "The rows", not in the order of this
block.

```json
{
      "rule": "modernize",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "code uses an older form where the module's Go version has a simpler one",
      "reason": "the older form is longer and easier to get wrong, such as a hand-written search loop.",
      "fix": "rewrite the code in the form the message names, such as slices.Contains",
      "fixture": "testdata/fixtures/modernize",
      "expect": [
        "has.go:5:2  slicescontains: Loop can be simplified using slices.Contains"
      ]
    },
{
      "rule": "thelper",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a test helper does not call t.Helper() first, or does not take *testing.T first as t",
      "reason": "a failure is then reported at the helper's line, not at the test that called it.",
      "fix": "make t.Helper() the first line of the helper, and pass the *testing.T first, named t",
      "fixture": "testdata/fixtures/thelper",
      "expect": [
        "sum_test.go:5:6  test helper function should start from t.Helper()"
      ]
    },
{
      "rule": "predeclared",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a variable, parameter or type takes the name of a built-in such as new, len or max",
      "reason": "the built-in cannot be used in that scope, and the reader can mistake one for the other.",
      "fix": "rename it, for example new to newValue",
      "fixture": "testdata/fixtures/predeclared",
      "expect": [
        "rename.go:6:20  new: shadows predeclared identifier"
      ]
    },
{
      "rule": "unparam",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an unexported function has a parameter or a result that does nothing",
      "reason": "callers pass or check values that change nothing, which hides dead code or a bug.",
      "fix": "remove the parameter or result and update the callers, or use the parameter",
      "fixture": "testdata/fixtures/unparam",
      "expect": [
        "greet.go:10:26  format - loud is unused"
      ]
    },
{
      "rule": "staticcheck",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "code that staticcheck marks as a bug, a misuse of the standard library or a needless form",
      "reason": "such code does not do what it seems to do, such as a call whose result is thrown away.",
      "fix": "change the code as the message says, or suppress with //nolint:staticcheck // <reason>",
      "fixture": "testdata/fixtures/staticcheck",
      "expect": [
        "clean.go:7:2  SA4017: TrimSpace doesn't have side effects and its return value is ignored"
      ]
    },
{
      "rule": "dupword",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a comment or a string repeats a word, as in \"the the\"",
      "reason": "a repeated word is a typo that ends up in the documentation and in messages.",
      "fix": "delete the repeated word",
      "fixture": "testdata/fixtures/dupword",
      "expect": [
        "conf.go:5:1  Duplicate words (the) found"
      ]
    },
{
      "rule": "gocritic",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "code that go-critic's default checks mark as a likely bug or a needlessly hard form",
      "reason": "such forms often hide bugs, such as an append whose result shares memory with another slice.",
      "fix": "rewrite the code as the message says, or suppress with //nolint:gocritic // <reason>",
      "fixture": "testdata/fixtures/gocritic",
      "expect": [
        "merge.go:5:9  appendAssign: append result not assigned to the same slice"
      ]
    },
{
      "rule": "ineffassign",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a value is assigned to a variable and never read",
      "reason": "the assignment does nothing, and often a check or a use of the value was forgotten.",
      "fix": "remove the assignment, or use the value before it is overwritten",
      "fixture": "testdata/fixtures/ineffassign",
      "expect": [
        "label.go:7:2  ineffectual assignment to name"
      ]
    },
{
      "rule": "unused",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an unexported function, type, constant, variable or field is never used",
      "reason": "dead code misleads the reader and can hide a call that was forgotten.",
      "fix": "delete the declaration, or call it where it was meant to be called",
      "silencers": [
        "^//lint:(ignore|file-ignore) ([^ ]*,)?U1000(,[^ ]*)?( |$)"
      ],
      "fixture": "testdata/fixtures/unused",
      "expect": [
        "slug.go:10:6  func trimDashes is unused"
      ]
    },
{
      "rule": "wastedassign",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a variable gets a value that every path overwrites before reading it",
      "reason": "the first value is dead and makes the reader think it matters.",
      "fix": "declare the variable with var instead (var port int), or remove the first assignment",
      "fixture": "testdata/fixtures/wastedassign",
      "expect": [
        "pick.go:5:2  assigned to port, but reassigned without using the value"
      ]
    },
{
      "rule": "goimports",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an import block is not as goimports writes it, such as an import of a package whose name differs from its folder",
      "reason": "one form of imports keeps diffs small and shows which package a name comes from.",
      "fix": "go tool floor fix",
      "formatter": true,
      "fixture": "testdata/fixtures/goimports",
      "expect": [
        "shout.go:4:1  File is not properly formatted"
      ]
    },
{
      "rule": "misspell",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a comment, string or name holds a common English misspelling",
      "reason": "misspellings make documentation, messages and searches harder to use.",
      "fix": "correct the spelling as the message gives it",
      "fixture": "testdata/fixtures/misspell",
      "expect": [
        "recv.go:3:34  `recieved` is a misspelling of `received`"
      ]
    },
{
      "rule": "unconvert",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a value is converted to the type it already has",
      "reason": "the conversion does nothing and hides what the types really are.",
      "fix": "remove the conversion",
      "fixture": "testdata/fixtures/unconvert",
      "expect": [
        "size.go:7:17  unnecessary conversion"
      ]
    },
{
      "rule": "usetesting",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a test calls os.Setenv, os.MkdirTemp, os.CreateTemp or os.Chdir instead of the testing method",
      "reason": "the change outlives the test and leaks into the tests that run after it.",
      "fix": "use t.Setenv, t.TempDir or t.Chdir, as the message says",
      "fixture": "testdata/fixtures/usetesting",
      "expect": [
        "mode_test.go:9:12  os.Setenv() could be replaced by t.Setenv() in TestCurrent"
      ]
    }
```

each in its place of "The rows" (for example `modernize` after `gofumpt`). Four rules are alone only
on a narrow case (G51; W26 to W29): `ineffassign` and `wastedassign` each report the common case
together; `goimports` reports every plain layout fault with `gofumpt`. They are built until the
maintainer says otherwise.

The fixtures, byte for byte from H7b's folder `fixtures/<rule>/`:

`testdata/fixtures/staticcheck/clean.go`:

```go
package clean

import "strings"

// Name returns the name without surrounding spaces.
func Name(s string) string {
	strings.TrimSpace(s)
	return s
}
```

`testdata/fixtures/staticcheck/go.mod`:

```
module example.com/staticcheck

go 1.26.0
```

`testdata/fixtures/unused/go.mod`:

```
module example.com/unused

go 1.26.0
```

`testdata/fixtures/unused/slug.go`:

```go
package slug

import "strings"

// Make turns a title into a slug.
func Make(title string) string {
	return strings.ToLower(strings.ReplaceAll(title, " ", "-"))
}

func trimDashes(s string) string {
	return strings.Trim(s, "-")
}
```

`testdata/fixtures/ineffassign/go.mod`:

```
module example.com/ineffassign

go 1.26.0
```

`testdata/fixtures/ineffassign/label.go`:

```go
package label

import "fmt"

// Format names the item with the given id.
var Format = func(id int) string {
	name := "item"
	name = fmt.Sprintf("item-%d", id)
	return name
}
```

`testdata/fixtures/wastedassign/go.mod`:

```
module example.com/wastedassign

go 1.26.0
```

`testdata/fixtures/wastedassign/pick.go`:

```go
package pick

// Port returns the port for scheme.
func Port(scheme string) int {
	port := 0
	if scheme == "https" {
		port = 443
	} else {
		port = 80
	}
	return port
}
```

`testdata/fixtures/unparam/go.mod`:

```
module example.com/unparam

go 1.26.0
```

`testdata/fixtures/unparam/greet.go`:

```go
package greet

import "fmt"

// Hello greets name.
func Hello(name string) string {
	return format(name, true)
}

func format(name string, loud bool) string {
	return fmt.Sprintf("hello, %s", name)
}
```

`testdata/fixtures/unconvert/go.mod`:

```
module example.com/unconvert

go 1.26.0
```

`testdata/fixtures/unconvert/size.go`:

```go
package size

// Total adds up the sizes.
func Total(sizes []int64) int64 {
	var total int64
	for _, s := range sizes {
		total += int64(s)
	}
	return total
}
```

`testdata/fixtures/predeclared/go.mod`:

```
module example.com/predeclared

go 1.26.0
```

`testdata/fixtures/predeclared/rename.go`:

```go
package rename

import "strings"

// Apply replaces old with new in s.
func Apply(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}
```

`testdata/fixtures/modernize/go.mod`:

```
module example.com/modernize

go 1.26.0
```

`testdata/fixtures/modernize/has.go`:

```go
package has

// Name reports whether names holds want.
func Name(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
```

`testdata/fixtures/gocritic/go.mod`:

```
module example.com/gocritic

go 1.26.0
```

`testdata/fixtures/gocritic/merge.go`:

```go
package merge

// Both returns a followed by b.
func Both(a, b []string) []string {
	all := append(a, b...)
	return all
}
```

`testdata/fixtures/thelper/go.mod`:

```
module example.com/thelper

go 1.26.0
```

`testdata/fixtures/thelper/sum.go`:

```go
package sum

// Add adds a and b.
func Add(a, b int) int {
	return a + b
}
```

`testdata/fixtures/thelper/sum_test.go`:

```go
package sum

import "testing"

func assertEqual(t *testing.T, got, want int) {
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestAdd(t *testing.T) {
	assertEqual(t, Add(2, 3), 5)
}
```

`testdata/fixtures/usetesting/go.mod`:

```
module example.com/usetesting

go 1.26.0
```

`testdata/fixtures/usetesting/mode.go`:

```go
package mode

import "os"

// Current returns the APP_MODE variable.
func Current() string {
	return os.Getenv("APP_MODE")
}
```

`testdata/fixtures/usetesting/mode_test.go`:

```go
package mode

import (
	"os"
	"testing"
)

func TestCurrent(t *testing.T) {
	if err := os.Setenv("APP_MODE", "test"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != "test" {
		t.Errorf("got %q", got)
	}
}
```

`testdata/fixtures/dupword/conf.go`:

```go
package conf

import "os"

// Load reads the the config file at path.
func Load(path string) ([]byte, error) {
	return os.ReadFile(path)
}
```

`testdata/fixtures/dupword/go.mod`:

```
module example.com/dupword

go 1.26.0
```

`testdata/fixtures/misspell/go.mod`:

```
module example.com/misspell

go 1.26.0
```

`testdata/fixtures/misspell/recv.go`:

```go
package recv

// Next returns the next message recieved on ch.
func Next(ch <-chan string) string {
	return <-ch
}
```

`testdata/fixtures/goimports/go.mod`:

```
module example.com/goimports

go 1.26.0
```

`testdata/fixtures/goimports/internal/util/util.go`:

```go
package utils

import "strings"

// Upper upper-cases s.
func Upper(s string) string {
	return strings.ToUpper(s)
}
```

`testdata/fixtures/goimports/shout.go`:

```go
package shout

import (
	"example.com/goimports/internal/util"
)

// Loud upper-cases s.
func Loud(s string) string {
	return utils.Upper(s)
}
```

`internal/checks/testdata/lint-config.json` is the controller's reference configuration, byte for
byte (G12); `config verify` accepts it, and over every existing fixture with no tag set it gave no
finding but in `build-compile`, which is meant to have a type error, and in `compromised`, whose
dependency that run did not resolve. H8, point 3 then ran every existing fixture with its tag sets,
`compromised` with its dependency resolved, and found no issue but `build-compile`'s `typecheck`.
The file:

```json
{
  "version": "2",
  "run": {
    "relative-path-mode": "wd",
    "tests": true,
    "allow-parallel-runners": true
  },
  "output": {
    "formats": {
      "json": {
        "path": "stdout"
      }
    },
    "show-stats": false,
    "path-mode": "abs"
  },
  "linters": {
    "default": "none",
    "enable": [
      "errcheck",
      "modernize",
      "noctx",
      "thelper",
      "forcetypeassert",
      "predeclared",
      "unparam",
      "staticcheck",
      "errorlint",
      "musttag",
      "exhaustive",
      "dupword",
      "errchkjson",
      "gocritic",
      "ineffassign",
      "nilerr",
      "bodyclose",
      "makezero",
      "unused",
      "wastedassign",
      "recvcheck",
      "copyloopvar",
      "durationcheck",
      "gocheckcompilerdirectives",
      "misspell",
      "nilnesserr",
      "nolintlint",
      "reassign",
      "unconvert",
      "usetesting"
    ],
    "settings": {
      "errcheck": {
        "exclude-functions": [
          "fmt.Fprint(os.Stdout)",
          "fmt.Fprintf(os.Stdout)",
          "fmt.Fprintln(os.Stdout)"
        ]
      },
      "exhaustive": {
        "default-signifies-exhaustive": true
      }
    },
    "exclusions": {
      "generated": "strict"
    }
  },
  "formatters": {
    "enable": [
      "gofumpt",
      "goimports"
    ],
    "exclusions": {
      "generated": "strict"
    }
  },
  "issues": {
    "max-issues-per-linter": 0,
    "max-same-issues": 0,
    "uniq-by-line": false
  }
}
```

- [ ] **Step 1: Write the failing tests**

`internal/ledger/ledger_test.go`: `TestEmbeddedParses`' rules are those of "The rows" but
`vulnerabilities`, in its order, between `build` and `test`: 36 rows.

`internal/checks/lintconfig_test.go`:

```go
// TestTheEmbeddedLedgersConfiguration: the configuration of the ledger this version ships with is
// the reference that the trials ran (G12).
func TestTheEmbeddedLedgersConfiguration(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "lint-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := LintConfig(ledger.Embedded()); !reflect.DeepEqual(decoded(t, got), decoded(t, want)) {
		t.Fatalf("LintConfig(Embedded()) =\n%s\nwant\n%s", got, want)
	}
}
```

`internal/suppress/judge_test.go`: `TestTheEmbeddedSilencers` takes `unused` too:
`floor("exhaustive", "nilerr", "bodyclose", "makezero", "unused")`.

`cmd/floor/lint_test.go`:

```go
// TestOneSuppressionForTwoRulesOnOneLine is Review Focus 4: one suppression names both formatters
// that report one line; the run passes and counts it under each name (H3, section 1, f30 and f31).
func TestOneSuppressionForTwoRulesOnOneLine(t *testing.T) {
	spaced := "package main\n\nvar   spaced = 1%s\n\nvar _ = spaced\n"
	dir := floortest.Fixture(t, "clean")
	write := func(suppression string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "spaced.go"), []byte(fmt.Sprintf(spaced, suppression)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint")
	if code != 1 || !strings.Contains(out, "\n  gofumpt (1): ") || !strings.Contains(out, "\n  goimports (1): ") ||
		strings.Count(out, "\n    spaced.go:3:1  File is not properly formatted\n") != 2 {
		t.Fatalf("without the suppression: code %d, output:\n%s", code, out)
	}
	write(" //nolint:gofumpt,goimports // the spaces are this test's subject")
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint")
	if code != 0 || !strings.HasSuffix(out, "\nSuppressions in this repo: 2\n  gofumpt 1\n  goimports 1\nResult: PASS\n") {
		t.Fatalf("with the suppression: code %d, output:\n%s", code, out)
	}
}
```

Tried (H8, point 8): `spaced.go` in `clean` gives `spaced.go:3:1` from gofumpt and from goimports in
each tag set without the suppression, and no issue with it, and the scan counts `gofumpt 1` and
`goimports 1` with no finding.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./internal/ledger/ ./internal/suppress/ ./cmd/floor/`
Expected: FAIL: the rows are missing.

- [ ] **Step 3: Add the rows, the fixtures and the reference configuration**

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 12. `TestTheAssembledConfigurationIsValid` now verifies the configuration of
all 32 rule sets.

- [ ] **Step 5: Commit**

Message file: `Add the fourteen lint rows of the second half, and hold the configuration to the trials' reference`,
a blank line, then `Error surface: none added.`

```
git add internal/ledger internal/checks/lintconfig_test.go internal/checks/testdata/lint-config.json internal/suppress/judge_test.go cmd/floor/lint_test.go testdata/fixtures
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
