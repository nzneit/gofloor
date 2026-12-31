# gofloor

gofloor is a quality floor for Go projects: one command that a person, a coding agent and CI all
run, which accepts a commit or refuses it and says in plain text what to change. It is a working
name. gofloor is not a supported product: this repository is public and readable, and there is no
promise of support to anyone. It is licensed under the Apache License 2.0; see `LICENSE`.

## What it checks

`go tool floor check` runs eight checks, in this order:

| Check | What it verifies |
| --- | --- |
| `tidy` | `go.mod` and `go.sum` hold exactly what the code needs. |
| `compromised` | No dependency is a known malicious module. |
| `build` | Every package and every test compiles, and `go vet` finds nothing. |
| `lint` | Formatting and the fixed rule set. |
| `deadexport` | Every exported function or method that only this module can call is reached by one of its programs, its tests or its exported API. |
| `vulnerabilities` | No dependency and no package of the standard library has a known vulnerability that counts for the profile, has a published fix and is past the profile's grace period. |
| `test` | The tests pass with the race detector and, where files differ, without it and cgo, in a shuffled order that is the same for the same code. |
| `crap` | No function scores 30 or higher by the published CRAP formula, from its branches and the share of its statements that a test run that gofloor starts for it ran; from 30 branches no test clears a function, only a split. |

The rules behind the checks, with their numbers on real repositories, are in
[`docs/ledger.md`](docs/ledger.md). A finding of `crap` is silenced by `//nolint:crap // <reason>`
at the end of the line the finding names. A finding of `deadexport` is silenced by
`//nolint:deadexport // <reason>` at the end of the line it names, for a function that only a build
this floor does not make calls.

## How to start

For a new project, three commands after `go mod init example.com/project`:

```sh
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.3.0
go tool floor init
go tool floor check
```

An existing project runs four commands: the first two above, then `go tool floor fix`, then
`go tool floor check`. `fix` clears first what gofloor repairs itself. When the `go` line of an
existing `go.mod` has no patch number, such as `go 1.27`, and the file has no `toolchain` line,
gofloor checks the module with that release's first version, go1.27.0: its compiler and its
standard library, so `vulnerabilities` also reports what a later patch of Go has fixed. The Go
command downloads that version when the machine lacks it. Where it cannot, no check of the module
runs: gofloor exits with 2, or, when the root module's release is newer than the Go that runs
`go tool`, the Go command exits with 1 before gofloor starts. To choose the version yourself, give
the `go` line a patch number or add a `toolchain` line, such as `toolchain go1.27.5`, before
`go tool floor fix`.

`init` writes five files once and never overwrites one: `AGENTS.md`, `CLAUDE.md`, `.gitattributes`,
`.github/workflows/floor.yml` and `.github/dependabot.yml`. With `--profile strict` it writes
`floor.json` too. When the module is not at the root of its git repository, it writes the module's
files and prints the two repository files to place at the root, with the working directory set.

## The settings

`floor.json` at the module's root is optional; with no file the profile is `standard`.

- `profile` is `standard` or `strict`. `strict` has no grace period for a vulnerability, counts every
  vulnerable module the build requires, and its workflow runs the scheduled scan daily.
- `vulnerabilities.grace_days` and `vulnerabilities.counts` override the profile's two dials. A
  value looser than its profile needs a `reason` in the same object, or the run exits 2.
- `compromised.allow_unverified` is described under "The day the OSV archive breaks".
- `crap.exempt` lists folders, from the root module's folder, whose functions `crap` does not judge.
  It needs a `reason`, and every run of `check` that reaches the checks lists each folder with its
  number of functions.
- The schedule is not a setting. It is the `cron` line of `.github/workflows/floor.yml`: an adopter
  who wants another frequency edits that line, and one who changes the profile changes it too.

## The output and the exit codes

The output is plain text: a header, one summary line for each check, the findings grouped by rule
with the reason and the fix, the gaps, the suppressions in the repository, and a `Result:` line.

| Code | Meaning |
| --- | --- |
| 0 | Pass. Outside CI this includes named gaps, which the output lists. |
| 1 | The code does not meet the floor. |
| 2 | The check itself could not run. The author must not change code for it. |

In CI a named gap gives exit code 2; outside CI it gives 0. A run is in CI when the environment
variable `CI` is `true`; a CI system which does not set `CI` must set it for the check. Output with
no `Result:` line did not come from gofloor: report it and do not change code.

When a module names a newer Go release than the Go that built floor, as a nested module can, floor
has the Go command build it a second time under that module's toolchain, and that floor does the
run. In a repository whose modules name more than one release, the first line ends with the Go that
read the code, such as `read by go1.27.5`. When floor cannot be built again, every check of that
module is `error` and says why. The Go that built floor is the one that `go tool` uses in your root
module.

On your own machine the second build stays in Go's build cache, and a later run takes about 0.03 s
more. A CI job pays for the build on each run whose build cache does not hold it. The workflow that
`init` writes can restore a build cache, but setup-go does not renew a saved one until the Go
version or the `go.mod` at the repository's root changes, so the build can be missing from it. To
spare the build there, write `go-version: '1.27.5'` in place of the `go-version-file` line, with the
newest release that your modules name, and raise it with them. On your own machine,
`env GOTOOLCHAIN=go1.27.5 go tool floor check` does the same. Each module is still checked under its
own toolchain.

A floor started another way than by `go tool` gives a run that needs a second build to the gofloor
that the repository names. A release that `go install` or `go run` built has a checksum in its build
record, and starts only a gofloor with the same one. A floor built from a checkout has none: it
cannot tell a changed gofloor of the same version from itself, and a changed one can print any
result. So do not run a floor built from a checkout on a repository you do not trust, unless you
built it with a Go of the newest release that the repository's modules name: then there is no second
build.

## CI

`init` writes one job named `floor`. Making it a required check before a merge is a setting of the
repository, which gofloor cannot make. A push to a branch other than the default one starts a run
whose job `floor` is skipped, so a pull request from a branch of the repository shows it beside
its own run. The skipped job did not satisfy a required `floor` when that was tried: the merge
stayed blocked while the pull request's own run failed. A failed scheduled run is the notice: GitHub
tells whoever created the workflow or last changed its schedule line, and nobody else. GitHub
switches a scheduled workflow off in a public repository after 60 days without activity, and may
delay or drop a scheduled run. A check that needs longer than the workflow's `timeout-minutes` needs
that line raised: edit it. Leave room for a run without a build cache. After a change to the
`go.mod` at the repository's root, such as an upgrade of gofloor, the runs on the pull request have
none to restore until one of them has passed, since only a job that passes saves one. After the
merge the same holds on the default branch. A run without a build cache takes longer.

## The network

The first run needs the network to build golangci-lint, govulncheck and the analysis program of
`deadexport`, which gofloor builds from its own source on golang.org/x/tools. The tools use Go's own
resolver, so on a machine whose name lookup needs what that resolver does not implement, the Go
vulnerability database may not be reached; that is a named gap.

The Go command and govulncheck write Go's telemetry counters under your configuration folder.
gofloor has no telemetry. What it asks for itself is one public file, the OSV archive for Go, which
names nothing about your repository. The proxy and the checksum database learn each module's path and
version, the vulnerability database learns which advisories apply, and the matching of the archive is
local.

gofloor sets `GOTOOLCHAIN`, `GOWORK`, `GOFLAGS`, `GOEXPERIMENT`, `GOFIPS140` and `PWD`, the folder
the command runs in, for every Go command and, for analysis, `GOOS`, `GOARCH`, `GOAMD64` and
`CGO_ENABLED`; for the test run, the host's `GOOS` and `GOARCH`, `CGO_ENABLED` and the CPU level.
The one exception is the command that builds floor a second time: it gets `GOTOOLCHAIN`, `PWD` and
an empty `GOROOT` alone, and finds floor through your `GOFLAGS` and `go.work` as `go tool` does.
Every other variable passes through, and of your machine's settings it relies on those for fetching.
Each module is checked alone, without your `go.work`.

## Behind a proxy

Behind a proxy that intercepts TLS, the proxy's certificate authority must be among the host's root
certificates, or in the file or folders that `SSL_CERT_FILE` or `SSL_CERT_DIR` name. On macOS and
Windows, since Go 1.27, setting either replaces the system's verifier when your `go` line is 1.27 or
later.

`GOSUMDB=off` blocks every Go toolchain but the host's own unless `GOPROXY` is one `file://` folder,
apart from one exception for the proxy's own use. A module that then names another toolchain gets
exit code 2, and a root module that names a newer one makes `go tool` exit with 1 before gofloor
starts. The two forms that worked with no network: one `file://` folder with `GOSUMDB=off` or
`GONOSUMDB=golang.org/toolchain`, and one folder that also holds the checksum database's files.

## The day the OSV archive breaks

If the public archive breaks, or gofloor has no copy of the archive and a download fails,
`compromised` cannot give a verdict. With a written reason, two causes can pass as `unverified` on
every run: gofloor has no archive and a refresh did not give it one, or a record it cannot read, or
a value it does not know, concerns the module. Write in the root module's folder:

```json
{
  "compromised": {
    "allow_unverified": true,
    "reason": ""
  }
}
```

Write why between the quotes; an empty reason is refused. This changes no match: a dependency that a
readable record covers still fails, and an archive that cannot be opened or read is still exit code
2. While the setting is on, a malicious module named in a record gofloor cannot read, or any
malicious module while gofloor has no copy of the archive, goes unnoticed apart from a line in every
run's output. The run says when the setting is no longer needed.

## What is supported

"Supported" means the jobs pass on that system. Linux, macOS and Windows, each with the two most
recent Go releases, are supported; `docs/ledger.md` names the two. Anything else is expected to work
and not verified: processor architectures other than the one each runner offers, and Windows without
administrator rights.

## What is not in this version

Mutation testing, fuzzing, layers, a git hook, severity, an exception for one advisory or one malware
record, a whole local copy of the vulnerability database, a file of exempted old findings, a template
for new projects, targets other than `linux/amd64`, a second output format, GitHub annotations and
colour, checks of files that are not Go, and of releases, signatures, software bills of materials and
container images. A file that imports `"C"` is not vetted, linted or scanned; only a test run with
cgo on can compile it. `fix` applies no lint rule's own fix.
