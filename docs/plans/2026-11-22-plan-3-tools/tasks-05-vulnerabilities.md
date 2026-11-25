# Tasks 14 to 17: the check `vulnerabilities`

Read `README.md` first. Spec: 4.4; 5, rule 3; 5.1; 6.1; 6.2 whole; 7, the first two examples and
rule 5; 8, mechanic 4; 9.3, its paragraph on dates and the gaps; 12. Trial H5 whole: it is the
ground of these four tasks. Rulings G23 to G30.

### Task 14: Reading one run of govulncheck

**Files:**
- Create: `internal/checks/vulnerabilities.go` (`GoVulnDB`, `advisory`, `level`, `callSite`,
  `vulnRun`, `readVulnRun`, `unreachable`, `vulnRun.merge`)
- Modify: `internal/checks/check.go` (`Shared.VulnDB`)
- Create: `internal/checks/testdata/govulncheck/called.json`, `imported.json`, `reqonly.json`,
  `stderr/*.txt`
- Test: `internal/checks/vulnerabilities_internal_test.go` (package `checks`)

**Interfaces:**
- Consumes: plan 1's `tools.Output`.
- Produces: `const GoVulnDB = "https://vuln.go.dev"`
  The Go vulnerability database, the address main gives every run: the one
  address for which govulncheck tells a database it could not reach from one
  that answered with an error (H5, section 6; G24, J23).
- Produces: `type Shared struct { ...; VulnDB string }`
  Task 10's Shared, and VulnDB: the vulnerability database's address, as
  govulncheck's -db takes it.
- Produces: `type advisory struct { id, module, version, fixed string; level level; calls []callSite }`
  One advisory for one module as runs of govulncheck found it: its ID, the
  module and version as govulncheck names them ("stdlib" for the standard
  library), the fixed version, "" for none, the highest level of its findings,
  and the call sites in the checked module.
- Produces: `type level int`
  How far an advisory reaches the code, narrowest last: levelRequired (only its
  module is in the build), levelImported (its package is), levelCalled (its
  code is reached) (6.1; H5, section 3).
- Produces: `type callSite struct { file string; line int }`
  Where the checked module calls toward the vulnerable code: the file, a slash
  path from the module's folder as govulncheck gives it, and the line.
- Produces: `type vulnRun struct { published map[string]string; advisories []advisory }`
  One or more runs read: the published field of each advisory's osv message by
  ID, as written, and the advisories, sorted by ID, then module.
- Produces: `func readVulnRun(stdout, checked string) (vulnRun, error)`
  Reads the output of a govulncheck run that exited with 0, for the module
  whose path is checked. The error says what gofloor cannot read; with it the
  run is one that could not run (G24).
- Produces: `func unreachable(out tools.Output, address string) bool`
  Whether a run that did not exit with 0 is the database that could not be
  reached: address is GoVulnDB and a line of standard error holds
  `govulncheck: fetching vulnerabilities: Get "` (G24).
- Produces: `func (r *vulnRun) merge(b vulnRun)`
  Adds b to r: advisories by ID and module, each with the highest level and
  every call site once, and the published fields.

The reading (H5, sections 2 to 4):

1. Standard output is a sequence of JSON values, each an object with exactly one key among `config`,
   `SBOM`, `progress`, `osv` and `finding`; anything else is the error
   `<n>th message: <what>`, `n` counted from 1. Their order is not used.
2. An `osv` message gives `id` and `published`, kept as written. govulncheck writes a missing
   publication as `"published": "0001-01-01T00:00:00Z"`, not as an absent field (H8, finding 6).
3. A `finding` gives `osv`, `fixed_version` (absent for no fix) and `trace`, a non-empty list of
   frames with `module`, `version`, `package`, `function` and `position` (`filename`, `line`); an
   empty trace is an error.
4. The level is read from the first frame: `function` set is `levelCalled`, else `package` set is
   `levelImported`, else `levelRequired` (G25). The module and version are the first frame's.
5. A call site is the first frame after the first whose `module` is `checked`, its `filename` and
   `line` (G27); a called finding with no such frame gives none.
6. Findings merge by `osv` and module: the highest level, the first non-empty fixed version, and the
   call sites, each once, sorted by file and line. govulncheck gives one representative call stack
   for each vulnerable symbol in each run, so the call sites name some calls, not all, and runs of
   different tag sets can name different ones (H8, finding 5; J21).

- [ ] **Step 1: Write the recorded outputs and the failing tests**

`internal/checks/testdata/govulncheck/called.json` is H5's "Full JSON of one run for each level",
`called`, byte for byte but for one value: the `config` message's `db` held a path of the trial's
machine and holds `file:///db` here:

```json
{
  "config": {
    "protocol_version": "v1.0.0",
    "scanner_name": "govulncheck",
    "scanner_version": "v1.10.0",
    "db": "file:///db",
    "db_last_modified": "2026-06-01T00:00:00Z",
    "go_version": "go1.27.3",
    "scan_level": "symbol",
    "scan_mode": "source"
  }
}
{
  "SBOM": {
    "go_version": "go1.27.3",
    "modules": [
      {
        "path": "example.com/fxcalled"
      },
      {
        "path": "example.com/harmless",
        "version": "v1.0.0"
      },
      {
        "path": "stdlib",
        "version": "v1.27.3"
      }
    ],
    "roots": [
      "example.com/fxcalled/internal/greet",
      "example.com/fxcalled"
    ]
  }
}
{
  "progress": {
    "message": "Fetching vulnerabilities from the database..."
  }
}
{
  "osv": {
    "schema_version": "1.3.1",
    "id": "GO-2026-0003",
    "modified": "2026-06-01T00:00:00Z",
    "published": "2026-05-10T15:30:00Z",
    "summary": "Made-up flaw in strings.ToTitle",
    "details": "A made-up advisory for a test: strings.ToTitle in go1.26.0 and go1.27.0 to go1.27.3.",
    "affected": [
      {
        "package": {
          "name": "stdlib",
          "ecosystem": "Go"
        },
        "ranges": [
          {
            "type": "SEMVER",
            "events": [
              {
                "introduced": "0"
              },
              {
                "fixed": "1.26.1"
              },
              {
                "introduced": "1.27.0-0"
              },
              {
                "fixed": "1.27.4"
              }
            ]
          }
        ],
        "ecosystem_specific": {
          "imports": [
            {
              "path": "strings",
              "symbols": [
                "ToTitle"
              ]
            }
          ]
        }
      }
    ],
    "database_specific": {
      "url": "https://pkg.go.dev/vuln/GO-2026-0003",
      "review_status": "REVIEWED"
    }
  }
}
{
  "osv": {
    "schema_version": "1.3.1",
    "id": "GO-2026-0001",
    "modified": "2026-03-05T12:00:00Z",
    "published": "2026-03-02T10:00:00Z",
    "aliases": [
      "CVE-2026-99901"
    ],
    "summary": "Made-up flaw in Hello of example.com/harmless",
    "details": "A made-up advisory for a test: Hello is vulnerable before v1.1.0.",
    "affected": [
      {
        "package": {
          "name": "example.com/harmless",
          "ecosystem": "Go"
        },
        "ranges": [
          {
            "type": "SEMVER",
            "events": [
              {
                "introduced": "0"
              },
              {
                "fixed": "1.1.0"
              }
            ]
          }
        ],
        "ecosystem_specific": {
          "imports": [
            {
              "path": "example.com/harmless",
              "symbols": [
                "Hello"
              ]
            }
          ]
        }
      }
    ],
    "references": [
      {
        "type": "FIX",
        "url": "https://example.com/harmless/fix"
      }
    ],
    "database_specific": {
      "url": "https://pkg.go.dev/vuln/GO-2026-0001",
      "review_status": "REVIEWED"
    }
  }
}
{
  "osv": {
    "schema_version": "1.3.1",
    "id": "GO-2026-0002",
    "modified": "2026-04-01T08:00:00Z",
    "published": "2026-04-01T08:00:00Z",
    "summary": "Made-up flaw with no fix in example.com/harmless/extra",
    "details": "A made-up advisory for a test: no fixed version. It names a package that the module does not have, so it can only ever be found at module level.",
    "affected": [
      {
        "package": {
          "name": "example.com/harmless",
          "ecosystem": "Go"
        },
        "ranges": [
          {
            "type": "SEMVER",
            "events": [
              {
                "introduced": "0"
              }
            ]
          }
        ],
        "ecosystem_specific": {
          "imports": [
            {
              "path": "example.com/harmless/extra",
              "symbols": [
                "Run"
              ]
            }
          ]
        }
      }
    ],
    "database_specific": {
      "url": "https://pkg.go.dev/vuln/GO-2026-0002",
      "review_status": "REVIEWED"
    }
  }
}
{
  "progress": {
    "message": "Checking the code against the vulnerabilities..."
  }
}
{
  "finding": {
    "osv": "GO-2026-0003",
    "fixed_version": "v1.27.4",
    "trace": [
      {
        "module": "stdlib",
        "version": "v1.27.3"
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0001",
    "fixed_version": "v1.1.0",
    "trace": [
      {
        "module": "example.com/harmless",
        "version": "v1.0.0"
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0002",
    "trace": [
      {
        "module": "example.com/harmless",
        "version": "v1.0.0"
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0003",
    "fixed_version": "v1.27.4",
    "trace": [
      {
        "module": "stdlib",
        "version": "v1.27.3",
        "package": "strings"
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0001",
    "fixed_version": "v1.1.0",
    "trace": [
      {
        "module": "example.com/harmless",
        "version": "v1.0.0",
        "package": "example.com/harmless"
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0001",
    "fixed_version": "v1.1.0",
    "trace": [
      {
        "module": "example.com/harmless",
        "version": "v1.0.0",
        "package": "example.com/harmless",
        "function": "Hello",
        "position": {
          "filename": "harmless.go",
          "offset": 94,
          "line": 5,
          "column": 6
        }
      },
      {
        "module": "example.com/fxcalled",
        "package": "example.com/fxcalled/internal/greet",
        "function": "Greet",
        "position": {
          "filename": "internal/greet/greet.go",
          "offset": 268,
          "line": 12,
          "column": 39
        }
      }
    ]
  }
}
{
  "finding": {
    "osv": "GO-2026-0003",
    "fixed_version": "v1.27.4",
    "trace": [
      {
        "module": "stdlib",
        "version": "v1.27.3",
        "package": "strings",
        "function": "ToTitle",
        "position": {
          "filename": "src/strings/strings.go",
          "offset": 19290,
          "line": 749,
          "column": 6
        }
      },
      {
        "module": "example.com/fxcalled",
        "package": "example.com/fxcalled/internal/greet",
        "function": "Greet",
        "position": {
          "filename": "internal/greet/greet.go",
          "offset": 253,
          "line": 12,
          "column": 24
        }
      }
    ]
  }
}
```

`imported.json` and `reqonly.json` are H5's `imported` and `reqonly` outputs, one message to a line
as `jq -c` printed them, with the same change of `db`:

```
{"config":{"protocol_version":"v1.0.0","scanner_name":"govulncheck","scanner_version":"v1.10.0","db":"file:///db","db_last_modified":"2026-06-01T00:00:00Z","go_version":"go1.27.3","scan_level":"symbol","scan_mode":"source"}}
{"SBOM":{"go_version":"go1.27.3","modules":[{"path":"example.com/fximported"},{"path":"example.com/harmless","version":"v1.0.0"},{"path":"stdlib","version":"v1.27.3"}],"roots":["example.com/fximported"]}}
{"progress":{"message":"Fetching vulnerabilities from the database..."}}
{"osv":{"schema_version":"1.3.1","id":"GO-2026-0003","modified":"2026-06-01T00:00:00Z","published":"2026-05-10T15:30:00Z","summary":"Made-up flaw in strings.ToTitle","details":"A made-up advisory for a test: strings.ToTitle in go1.26.0 and go1.27.0 to go1.27.3.","affected":[{"package":{"name":"stdlib","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.26.1"},{"introduced":"1.27.0-0"},{"fixed":"1.27.4"}]}],"ecosystem_specific":{"imports":[{"path":"strings","symbols":["ToTitle"]}]}}],"database_specific":{"url":"https://pkg.go.dev/vuln/GO-2026-0003","review_status":"REVIEWED"}}}
{"osv":{"schema_version":"1.3.1","id":"GO-2026-0001","modified":"2026-03-05T12:00:00Z","published":"2026-03-02T10:00:00Z","aliases":["CVE-2026-99901"],"summary":"Made-up flaw in Hello of example.com/harmless","details":"A made-up advisory for a test: Hello is vulnerable before v1.1.0.","affected":[{"package":{"name":"example.com/harmless","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.1.0"}]}],"ecosystem_specific":{"imports":[{"path":"example.com/harmless","symbols":["Hello"]}]}}],"references":[{"type":"FIX","url":"https://example.com/harmless/fix"}],"database_specific":{"url":"https://pkg.go.dev/vuln/GO-2026-0001","review_status":"REVIEWED"}}}
{"osv":{"schema_version":"1.3.1","id":"GO-2026-0002","modified":"2026-04-01T08:00:00Z","published":"2026-04-01T08:00:00Z","summary":"Made-up flaw with no fix in example.com/harmless/extra","details":"A made-up advisory for a test: no fixed version. It names a package that the module does not have, so it can only ever be found at module level.","affected":[{"package":{"name":"example.com/harmless","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}],"ecosystem_specific":{"imports":[{"path":"example.com/harmless/extra","symbols":["Run"]}]}}],"database_specific":{"url":"https://pkg.go.dev/vuln/GO-2026-0002","review_status":"REVIEWED"}}}
{"progress":{"message":"Checking the code against the vulnerabilities..."}}
{"finding":{"osv":"GO-2026-0003","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3"}]}}
{"finding":{"osv":"GO-2026-0001","fixed_version":"v1.1.0","trace":[{"module":"example.com/harmless","version":"v1.0.0"}]}}
{"finding":{"osv":"GO-2026-0002","trace":[{"module":"example.com/harmless","version":"v1.0.0"}]}}
{"finding":{"osv":"GO-2026-0001","fixed_version":"v1.1.0","trace":[{"module":"example.com/harmless","version":"v1.0.0","package":"example.com/harmless"}]}}
```

```
{"config":{"protocol_version":"v1.0.0","scanner_name":"govulncheck","scanner_version":"v1.10.0","db":"file:///db","db_last_modified":"2026-06-01T00:00:00Z","go_version":"go1.27.3","scan_level":"symbol","scan_mode":"source"}}
{"SBOM":{"go_version":"go1.27.3","modules":[{"path":"example.com/fxreqonly"},{"path":"stdlib","version":"v1.27.3"}],"roots":["example.com/fxreqonly"]}}
{"progress":{"message":"Fetching vulnerabilities from the database..."}}
{"osv":{"schema_version":"1.3.1","id":"GO-2026-0003","modified":"2026-06-01T00:00:00Z","published":"2026-05-10T15:30:00Z","summary":"Made-up flaw in strings.ToTitle","details":"A made-up advisory for a test: strings.ToTitle in go1.26.0 and go1.27.0 to go1.27.3.","affected":[{"package":{"name":"stdlib","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.26.1"},{"introduced":"1.27.0-0"},{"fixed":"1.27.4"}]}],"ecosystem_specific":{"imports":[{"path":"strings","symbols":["ToTitle"]}]}}],"database_specific":{"url":"https://pkg.go.dev/vuln/GO-2026-0003","review_status":"REVIEWED"}}}
{"progress":{"message":"Checking the code against the vulnerabilities..."}}
{"finding":{"osv":"GO-2026-0003","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3"}]}}
```

The files of `internal/checks/testdata/govulncheck/stderr/`, each one line from H5, section 6,
followed by a newline (the paths of the trial's machine replaced as named):

| File | Line |
| --- | --- |
| `unreachable.txt` | `govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": dial tcp: lookup vuln.go.dev on 127.0.0.53:53: read udp 127.0.0.1:57592->127.0.0.53:53: read: connection refused` |
| `proxy-refused.txt` | `govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": proxyconnect tcp: dial tcp 127.0.0.1:1: connect: connection refused` |
| `proxy-forbidden.txt` | `govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": Forbidden` |
| `proxy-bad-gateway.txt` | `govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": Bad Gateway` |
| `status.txt` | `govulncheck: fetching vulnerabilities: HTTP GET http://127.0.0.1:37855/index/modules.json.gz returned unexpected status: 404 Not Found` |
| `unrecognized.txt` | `creating client: unrecognized vulndb format; see https://go.dev/security/vuln/database#api for accepted schema` |
| `not-json.txt` | `govulncheck: fetching vulnerabilities: invalid character 'h' in literal true (expecting 'r')` |
| `gzip.txt` | `govulncheck: fetching vulnerabilities: gzip: invalid header` |
| `eof.txt` | `govulncheck: fetching vulnerabilities: unexpected EOF` |
| `missing-folder.txt` | `creating client: stat /db/missing: no such file or directory` (the trial's folder replaced by `/db`) |
| `missing-advisory.txt` | `govulncheck: fetching vulnerabilities: open ID/GO-2026-0001.json: no such file or directory` |
| `status-500.txt` | `govulncheck: fetching vulnerabilities: HTTP GET http://127.0.0.1:42125/index/modules.json.gz returned unexpected status: 500 Internal Server Error` |
| `status-403.txt` | `govulncheck: fetching vulnerabilities: HTTP GET http://127.0.0.1:40347/index/modules.json.gz returned unexpected status: 403 Forbidden` |

These files, like the expected outputs copied from the spec, hold the real address as text; no test
source holds it.

In `internal/checks/vulnerabilities_internal_test.go`:

```go
// govulncheckOut gives testdata/govulncheck/<name>.
func govulncheckOut(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "govulncheck", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadVulnRun(t *testing.T) {
	site := []callSite{{file: "internal/greet/greet.go", line: 12}}
	tests := []struct {
		file, checked string
		want          []advisory
	}{
		{"called.json", "example.com/fxcalled", []advisory{
			{id: "GO-2026-0001", module: "example.com/harmless", version: "v1.0.0", fixed: "v1.1.0", level: levelCalled, calls: site},
			{id: "GO-2026-0002", module: "example.com/harmless", version: "v1.0.0", level: levelRequired},
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelCalled, calls: site},
		}},
		{"imported.json", "example.com/fximported", []advisory{
			{id: "GO-2026-0001", module: "example.com/harmless", version: "v1.0.0", fixed: "v1.1.0", level: levelImported},
			{id: "GO-2026-0002", module: "example.com/harmless", version: "v1.0.0", level: levelRequired},
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelRequired},
		}},
		{"reqonly.json", "example.com/fxreqonly", []advisory{
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelRequired},
		}},
	}
	for _, tt := range tests {
		r, err := readVulnRun(govulncheckOut(t, tt.file), tt.checked)
		if err != nil || !reflect.DeepEqual(r.advisories, tt.want) {
			t.Errorf("%s: %+v, %v; want %+v", tt.file, r.advisories, err, tt.want)
		}
		if tt.file == "called.json" && (r.published["GO-2026-0001"] != "2026-03-02T10:00:00Z" || r.published["GO-2026-0003"] != "2026-05-10T15:30:00Z") {
			t.Errorf("published %v", r.published)
		}
	}
}

func TestAStreamGofloorCannotRead(t *testing.T) {
	for _, stdout := range []string{
		"not JSON",
		`{"config":{},"SBOM":{}}`,
		`{"verdict":{}}`,
		`[]`,
		`{"finding":{"osv":"GO-2026-0001","trace":[]}}`,
		`{"osv":{"id":"GO-2026-0001"}}` + "\n" + `{"finding":`,
	} {
		if _, err := readVulnRun(stdout, "example.com/m"); err == nil {
			t.Errorf("%q read with no error", stdout)
		}
	}
}

// TestUnreachable takes each distinct line of H5's table of section 6 that ends with exit code 1:
// only the words that net/http gives a failed request, with the real address, are the database that
// could not be reached (G24); a 404, 500 or 403 status, unreadable data and a missing file could
// not run.
func TestUnreachable(t *testing.T) {
	gap := map[string]bool{"unreachable.txt": true, "proxy-refused.txt": true, "proxy-forbidden.txt": true, "proxy-bad-gateway.txt": true}
	entries, err := os.ReadDir(filepath.Join("testdata", "govulncheck", "stderr"))
	if err != nil || len(entries) != 13 {
		t.Fatalf("%d files, %v", len(entries), err)
	}
	for _, e := range entries {
		out := tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: govulncheckOut(t, filepath.Join("stderr", e.Name()))}
		if got := unreachable(out, GoVulnDB); got != gap[e.Name()] {
			t.Errorf("%s with the real address: %v", e.Name(), got)
		}
		if unreachable(out, "file:///db") {
			t.Errorf("%s with another address: a gap", e.Name())
		}
	}
}

func TestMerge(t *testing.T) {
	r := vulnRun{published: map[string]string{"GO-1": "2026-01-01T00:00:00Z"}, advisories: []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelImported}}}
	r.merge(vulnRun{published: map[string]string{"GO-2": "2026-02-01T00:00:00Z"}, advisories: []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelCalled, calls: []callSite{{"b.go", 3}, {"a.go", 9}}},
		{id: "GO-2", module: "m", version: "v1.0.0", level: levelRequired}}})
	r.merge(vulnRun{advisories: []advisory{{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelRequired, calls: []callSite{{"a.go", 9}}}}})
	want := []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelCalled, calls: []callSite{{"a.go", 9}, {"b.go", 3}}},
		{id: "GO-2", module: "m", version: "v1.0.0", level: levelRequired},
	}
	if !reflect.DeepEqual(r.advisories, want) || len(r.published) != 2 {
		t.Fatalf("%+v", r)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/`
Expected: FAIL: `undefined: readVulnRun`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block and the reading
  above

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean.

- [ ] **Step 5: Commit**

Message file: `Read govulncheck's stream: the advisories, their levels and call sites, and the unreachable database`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A message that is not one object with one known key; an empty trace | expose | readVulnRun's error; the check makes the run one that could not run (G24) | `TestAStreamGofloorCannotRead` |
| A failed run with the real address and net/http's words | expose | unreachable: the named gap of 5.1 (G24) | `TestUnreachable` |
| A called finding with no frame in the checked module | define-out | no call site; the require line is printed instead (Task 15, rule 8) | `TestTheGraceClock`, the row "a called advisory with no call site in the module" (Task 15) |

Handlers callers must write: 1 (the check's, for a run that could not run or is the gap)
```

```
git add internal/checks/vulnerabilities.go internal/checks/check.go internal/checks/vulnerabilities_internal_test.go internal/checks/testdata/govulncheck
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 15: The profile, the grace clock and the texts

**Files:**
- Create: `internal/checks/grace.go` (`DateLookup`, `GoListDate`, the judgement of one advisory)
- Modify: `internal/checks/vulnerabilities.go` (`Vulnerabilities`), `internal/checks/check.go`
  (`Shared.Now`, `Shared.Dates`)
- Test: `internal/checks/grace_test.go`, `vulnerabilities_test.go` (package `checks_test`)

**Interfaces:**
- Consumes: Task 14; Task 4's `Pinned.Run`, `Pinned.Folder`; plan 1's `repo.RequireLine`,
  `settings.Policy`.
- Produces: `type Shared struct { ...; Now func() time.Time; Dates DateLookup }`
  Task 14's Shared, and the run's clock and the lookup of a module version's
  date (8, mechanic 4; G26), which the command fills and the suite fixes.
- Produces: `type DateLookup func(ctx context.Context, g tools.Go, module, version string) (time.Time, bool)`
  The time of a module version as the Go command records it (6.2, rule 2), for
  the module whose Go command is g; false when it cannot be read.
- Produces: `func GoListDate(ctx context.Context, g tools.Go, module, version string) (time.Time, bool)`
  The DateLookup of a real run: go list -m -json <module>@<version> in Plain,
  which needs no module and writes nothing in its folder (H5, section 10). The
  Time it prints; false for another exit code than 0, output it cannot read or
  the zero time.
- Produces: `var Vulnerabilities = Check{Name: "vulnerabilities", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: vulnerabilities}`
  The check that no advisory that counts is past its grace period, once for
  each tag set (6; G23): govulncheck's findings, the profile's two dials, the
  grace clock, and the named gap when the Go database cannot be reached.

`vulnerabilities` (registered in Task 16) does, in order:

1. `tool, ok := in.Ledger.Tool("govulncheck")`, and `in.Tools.Err`, as `lint` does, with
   `govulncheck` in the texts.
2. For each tag set: `in.Tools.Run(ctx, in.Go, tool, "-format", "json", "-db", in.VulnDB, "-test",
   ["-tags", <a,b>], "./...")`, the tags only for a set that is not empty (G23; H5, section 2). A `Run`
   error ends the check: `error`, note `govulncheck could not be had`, `Text` the error's lines
   through `GoCommandText`, as `lint` does.
3. A run with exit code 0 is read by `readVulnRun(out.Stdout, in.Module.GoMod.Module)`; its error is
   a run that could not run, with the text `govulncheck[ -tags <a,b>] printed what gofloor cannot
   read: <error>` and the printed lines. Another exit code is the gap when `unreachable(out,
   in.VulnDB)`, else a run that could not run (`couldNotRun`, command `govulncheck[ -tags <a,b>]`).
   Every run that could not run ends its text with the line that names the tool's folder (G7).
4. The runs that ran are merged.
5. An advisory counts when its level is at least the policy's `Counts`: `called` takes
   `levelCalled`; `imported` takes `levelImported` and `levelCalled`; `required` takes all (6.1;
   G25). An advisory that does not count is neither printed nor counted (J18).
6. Each advisory that counts is judged (6.2; G26): no fixed version is "no published fix", whatever
   its dates. With a fixed version, its publication is the `published` of its osv message read as
   RFC 3339; an absent, unreadable or zero time makes it an advisory whose date gofloor cannot read.
   The fixed version's date is `in.Dates(ctx, in.Go, module, fixed)`; for `stdlib` it is
   `in.Dates(ctx, in.Go, "golang.org/toolchain", "v0.0.1-go"+<fixed without v>+".linux-amd64")`, asked
   only when the fixed version matches `^v\d+\.\d+\.\d+$`. For any other fixed version of `stdlib`
   (such as `v1.28.0-rc.1`) no date is asked: the clock starts at the publication, and the clock
   line is the one "Fixed texts" gives for a fix that is not a stable Go release (W32). Else the
   clock starts at the later of the publication and that date; at the publication alone, with the
   clock line, when that date cannot be read or lies after `in.Now()`. It fails from 00:00 UTC on
   the UTC day the clock starts plus `in.Policy.GraceDays` days: past grace when `in.Now()` is not
   before that time, else a warning.
7. The outcome (G24, G27): `FAIL` when an advisory is past grace: one `Group` of the rule
   `vulnerabilities` whose `Count` is the number of advisories past grace and whose `Lines` are their
   lines; the warnings, the advisories with no published fix, the advisories whose date cannot be
   read and the texts of runs that could not run, or of the gap, go in `Text`, in that order. Else
   `error` when a run could not run or an advisory's date cannot be read (with the same `Text`); else
   the gap when a run is the gap; else `ok`. The note is under "Fixed texts", "vulnerabilities".
8. Advisories are printed in ID order, then module order; the lines of one advisory are its first
   line, then each call site's line (a called advisory with call sites) or the require line (any
   other advisory of a module that is not `stdlib`), then the clock line when there is one, then the
   `Fix:` line when it has a fixed version. For `stdlib` with a fixed version that is not
   `v<x>.<y>.<z>`, the `Fix:` line names no command: it is the line "Fixed texts" gives for such a
   fix, with govulncheck's fixed version through `Printable` (W32).

- [ ] **Step 1: Write the failing tests**

`internal/checks/grace_test.go`:

```go
func TestGoListDate(t *testing.T) {
	tests := []struct {
		out  tools.Output
		want time.Time
		ok   bool
	}{
		{tools.Output{Stdout: "{\n\t\"Path\": \"example.com/harmless\",\n\t\"Version\": \"v1.1.0\",\n\t\"Time\": \"2026-01-01T00:00:00Z\"\n}\n"}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{tools.Output{Stdout: "{\"Path\":\"example.com/harmless\",\"Version\":\"v1.1.0\",\"Time\":\"0001-01-01T00:00:00Z\"}\n"}, time.Time{}, false},
		{tools.Output{Code: 1, Stderr: "go: example.com/harmless@v9.9.9: reading file:///proxy/example.com/harmless/@v/v9.9.9.info: no such file or directory\n"}, time.Time{}, false},
		{tools.Output{Stdout: "not JSON"}, time.Time{}, false},
	}
	for _, tt := range tests {
		var argv, env []string
		g := tools.Go{Dir: "/m", Toolchain: "go1.26.0", Env: []string{"GOOS=windows"}, Exec: func(_ context.Context, _ string, e []string, a []string) tools.Output {
			argv, env = a, e
			return tt.out
		}}
		got, ok := checks.GoListDate(context.Background(), g, "example.com/harmless", "v1.1.0")
		if !got.Equal(tt.want) || ok != tt.ok || !slices.Equal(argv, []string{"go", "list", "-m", "-json", "example.com/harmless@v1.1.0"}) ||
			!slices.Contains(env, "GOTOOLCHAIN=go1.26.0") || !slices.Contains(env, "GOOS=windows") {
			t.Errorf("%+v: %v, %v; ran %q", tt.out, got, ok, argv)
		}
	}
}
```

`internal/checks/vulnerabilities_test.go` drives the check with a fake govulncheck. Its helpers:

```go
// adv is one advisory of a fake govulncheck run: an osv message and one finding at the level,
// called through file:line of the module example.com/m when the level is "called"; an empty file
// gives a called finding with no frame in the module.
type adv struct{ id, module, version, fixed, published, level, file string; line int }

// vulnStream gives govulncheck's output for advs, one message to a line: for each an osv message,
// whose published is 0001-01-01T00:00:00Z when adv's published is empty, as govulncheck writes a
// missing one (H8, finding 6), and left out when it is the word absent; then its finding.
func vulnStream(advs ...adv) string

// vulnCase runs Vulnerabilities on a module example.com/m whose go.mod is the three lines
// "module example.com/m", "go 1.26.0" and "require example.com/parser v1.4.0", the last on line 5,
// with the policy, the clock now and dates, govulncheck answering every run with out, VulnDB
// file:///db and Dir the module's folder.
func vulnCase(t *testing.T, policy settings.Policy, now time.Time, dates checks.DateLookup, out tools.Output) checks.Result

// standard and strict are the profiles' policies; importedCounts is standard with Counts "imported"
// (6.1); noon is 2026-11-20 12:00 UTC.
var (
	standard, _    = settings.ForProfile("standard")
	strict, _      = settings.ForProfile("strict")
	importedCounts = func() settings.Policy { p := standard; p.Counts = "imported"; return p }()
	noon           = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
)

// on gives a DateLookup that knows one module version and answers false for every other.
func on(module, version string, at time.Time) checks.DateLookup

// noLookup gives a DateLookup that fails t when it is called.
func noLookup(t *testing.T) checks.DateLookup
```

```go
// TestTheGraceClock: each row is one advisory under one policy (6.1, 6.2; G26, G27).
func TestTheGraceClock(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	parser := func(published, level string) adv {
		return adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", published, level, "load.go", 9}
	}
	called := "  Called from load.go:9"
	fix := "  Fix: go get example.com/parser@v1.4.1"
	tests := []struct {
		name    string
		policy  settings.Policy
		dates   checks.DateLookup
		a       adv
		outcome checks.Outcome
		note    string
		lines   []string // the group's Lines when FAIL, else Text
	}{
		{"past grace", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called, fix}},
		{"inside grace", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-10T00:00:00Z", "called"), checks.OK, "1 inside grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  warning  fails from 2026-11-24", called, fix}},
		{"a late fix gets the period", standard, on("example.com/parser", "v1.4.1", time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC)), parser("2026-01-05T00:00:00Z", "called"), checks.OK, "1 inside grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  warning  fails from 2026-11-29", called, fix}},
		{"a fixed version dated after the clock", standard, on("example.com/parser", "v1.4.1", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called,
				"  The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 lies after this run's clock.", fix}},
		{"a fixed version whose date cannot be read", standard, on("", "", time.Time{}), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called,
				"  The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 could not be read.", fix}},
		{"the UTC day", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-05T23:30:00-02:00", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-11-20", called, fix}},
		{"no published fix", standard, on("", "", time.Time{}), adv{"GO-2026-0203", "example.com/parser", "v1.4.0", "", "2026-11-01T00:00:00Z", "called", "load.go", 9}, checks.OK, "1 with no published fix",
			[]string{"GO-2026-0203  example.com/parser v1.4.0  no published fix", called}},
		{"required does not count under standard", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-19T00:00:00Z", "required"), checks.OK, "", nil},
		{"strict counts it with no grace", strict, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-19T00:00:00Z", "required"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-11-19", "  Required at go.mod:5", fix}},
		{"a called advisory with no call site in the module", standard, on("example.com/parser", "v1.4.1", jan4), adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "", 0}, checks.Fail, "1 past grace", []string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", "  Required at go.mod:5", fix}},
		{"imported counts under a policy that counts imported", importedCounts, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "imported"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", "  Required at go.mod:5", fix}},
		{"required does not count under a policy that counts imported", importedCounts, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "required"), checks.OK, "", nil},
		{"the standard library", standard, on("golang.org/toolchain", "v0.0.1-go1.27.4.linux-amd64", time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC)),
			adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.27.4", "2026-06-01T00:00:00Z", "called", "load.go", 9}, checks.Fail, "1 past grace",
			[]string{"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-06-15", called, "  Fix: go get toolchain@go1.27.4"}},
		{"a standard library fix that is not a stable release", standard, noLookup(t), adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.28.0-rc.1", "2026-06-01T00:00:00Z", "called", "load.go", 9}, checks.Fail, "1 past grace", []string{"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-06-15", called, "  The clock starts at the publication on 2026-06-01: the fix, v1.28.0-rc.1, is not a stable Go release, and gofloor reads no date for it.", "  Fix: raise the toolchain line to a stable Go release that holds the fix (govulncheck names v1.28.0-rc.1)"}},
	}
	for _, tt := range tests {
		res := vulnCase(t, tt.policy, noon, tt.dates, tools.Output{Stdout: vulnStream(tt.a)})
		got := res.Text
		if res.Outcome == checks.Fail {
			got = res.Groups[0].Lines
		}
		if res.Outcome != tt.outcome || res.Note != tt.note || !slices.Equal(got, tt.lines) {
			t.Errorf("%s: %+v; want %v, %q, %q", tt.name, res, tt.outcome, tt.note, tt.lines)
		}
	}
}
```

`vulnCase`'s `go.mod` is always
`module example.com/m\n\ngo 1.26.0\n\nrequire example.com/parser v1.4.0\n`, so a require line is
line 5. The last row is at the called level, which `standard` counts, so the advisory is judged:
`noLookup(t)` fails the test if the check asks any date, so the row proves that no date is asked for
a standard-library fix that is not `v<x>.<y>.<z>`, and it holds that fix's two texts, the clock line
and the `Fix:` line that names no command (W32).

```go
func TestAnAdvisoryWhoseDateCannotBeRead(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	broken := adv{"GO-2026-0204", "example.com/parser", "v1.4.0", "v1.4.1", "", "called", "load.go", 9}
	absent := broken
	absent.published = "absent"
	text := "The advisory GO-2026-0204 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out."
	for _, a := range []adv{broken, absent} { // the zero time, as govulncheck writes it; the field left out
		res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(a)})
		if res.Outcome != checks.Error || res.Note != "an advisory has no publication date that gofloor can read" || !slices.Contains(res.Text, text) {
			t.Fatalf("published %q: %+v", a.published, res)
		}
	}
	failing := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(broken, failing)})
	if res.Outcome != checks.Fail || res.Note != "1 past grace" || !slices.Contains(res.Text, text) {
		t.Fatalf("with a failing advisory: %+v", res)
	}
}

func TestTheNoteCountsEachState(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	advs := []adv{
		{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9},
		{"GO-2026-0202", "example.com/parser", "v1.4.0", "v1.4.1", "2026-11-10T00:00:00Z", "called", "load.go", 9},
		{"GO-2026-0203", "example.com/parser", "v1.4.0", "", "2026-11-01T00:00:00Z", "called", "load.go", 9},
	}
	res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(advs...)})
	if res.Outcome != checks.Fail || res.Note != "1 past grace, 1 inside it, 1 with no published fix" || res.Groups[0].Count != 1 {
		t.Fatalf("%+v", res)
	}
}

// TestTheGapAndTheRunsThatCouldNotRun: with the real address the words of net/http are the gap;
// any other failure could not run (5.1; 6.2, rule 6; G24).
func TestTheGapAndTheRunsThatCouldNotRun(t *testing.T) {
	refused := "govulncheck: fetching vulnerabilities: Get \"" + checks.GoVulnDB + "/index/modules.json.gz\": proxyconnect tcp: dial tcp 127.0.0.1:1: connect: connection refused\n"
	res := vulnCaseAt(t, checks.GoVulnDB, tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: refused})
	if res.Outcome != checks.Gap || res.Note != "the vulnerability database could not be reached" ||
		res.Gap != "the Go vulnerability database could not be reached, so no advisory was checked" ||
		res.Text[0] != "govulncheck could not reach the Go vulnerability database:" || res.Text[1] != "  "+strings.TrimSuffix(refused, "\n") {
		t.Fatalf("%+v", res)
	}
	res = vulnCaseAt(t, "file:///db", tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: refused})
	if res.Outcome != checks.Error || res.Note != "govulncheck could not run" || res.Text[0] != "govulncheck exited with 1:" {
		t.Fatalf("another address: %+v", res)
	}
}
```

`vulnCaseAt` is `vulnCase` with the standard policy, `noon`, no dates and the address given.

```go
// vulnRuns runs Vulnerabilities as vulnCase does, with the tag plan tags and govulncheck answering
// every run with vulnStream(), and gives the argument lists govulncheck got.
func vulnRuns(t *testing.T, tags repo.TagPlan) [][]string

// TestVulnerabilitiesRunsOncePerTagSet: one run of govulncheck for each tag set, with the test files
// and the set's tags before ./... (5, rule 3; 6.2, rule 5; G23).
func TestVulnerabilitiesRunsOncePerTagSet(t *testing.T) {
	runs := vulnRuns(t, repo.TagPlan{Sets: [][]string{{}, {"e2e"}, {"a", "b"}}})
	base := []string{"-format", "json", "-db", "file:///db", "-test"}
	want := [][]string{
		append(slices.Clone(base), "./..."),
		append(slices.Clone(base), "-tags", "e2e", "./..."),
		append(slices.Clone(base), "-tags", "a,b", "./..."),
	}
	if !reflect.DeepEqual(runs, want) {
		t.Fatalf("runs %q, want %q", runs, want)
	}
}
```

Only the argument list carries 6.2, rule 5 and 5, rule 3 for this check: a dropped `-test` or
`-tags` would pass every other test and scan less with no word.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/`
Expected: FAIL: `undefined: checks.GoListDate`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block, the rules above
  and the texts of "Fixed texts"

The require line of rule 8 is `Required at <go.mod's path from in.Dir>:<repo.RequireLine>`, or
`Required in <that path>` when the line is not found; the path goes through `Printable`. A call
site's line is `Called from <path>:<line>`, the path being the file joined to the module's folder,
made relative to `in.Dir` with the host's separator and passed through `Printable` (G27).

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 14.

- [ ] **Step 5: Commit**

Message file: `Judge govulncheck's findings by the profile and the grace clock`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| The fixed version's date cannot be read, or lies after the clock | define-out | the clock starts at the publication, and the line says so (6.2, rule 2) | `TestTheGraceClock` |
| An advisory that counts, with a fix and no readable publication | aggregate | error, unless another fails (G26, W18) | `TestAnAdvisoryWhoseDateCannotBeRead` |
| The database could not be reached | expose | the named gap of 5.1; exit code 2 in CI (6.2, rule 6) | `TestTheGapAndTheRunsThatCouldNotRun` |
| A run that could not run | aggregate | error, or beside the findings under FAIL (5, rule 10) | `TestTheGapAndTheRunsThatCouldNotRun` |
| GoListDate's failures | expose | false, which the clock's rule handles | `TestGoListDate` |

Handlers callers must write: 0
```

```
git add internal/checks/grace.go internal/checks/vulnerabilities.go internal/checks/check.go internal/checks/grace_test.go internal/checks/vulnerabilities_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 16: The row `vulnerabilities`, its fixture and the suite's database

**Files:**
- Create: `internal/floortest/vulndb.go` (`VulnDB`); test in `internal/floortest/floortest_test.go`
- Create: `testdata/vulndb/default/GO-2026-0201.json`, `testdata/vulndb/variants/*.json`
- Create: `testdata/modproxy/example.com/parser/v1.4.0/go.mod`, `parser.go`
- Create: `testdata/fixtures/vulnerabilities/go.mod`, `go.sum`, `load.go`
- Modify: `internal/ledger/ledger.json`, `ledger_test.go`; `internal/checks/registry.go`,
  `registry_test.go`
- Modify: `cmd/floor/main.go`, `run.go` (`invocation.vulnDB`, `invocation.dates`), `run_test.go`
  (`testInvocation`, `runFloorDB`, `testDates`), `proofs_test.go`, `compromised_test.go`

**Interfaces:**
- Consumes: Task 15.
- Produces: `func VulnDB(t testing.TB, set string, names ...string) string`
  The file:// address of a new folder laid out as a Go vulnerability database
  (H5, section 1), holding the advisories of testdata/vulndb/<set>, all or the
  files named, with the index and db.json that govulncheck reads.
- Produces: `func All() []Check`
  tidy, compromised, build, lint, vulnerabilities and test, the order of
  section 5.
- Produces: `type invocation struct { ...; vulnDB string; dates checks.DateLookup }`
  Task 11's invocation, and the vulnerability database's address and the
  lookup of a module version's date (G8); main gives checks.GoVulnDB and
  checks.GoListDate, the tests a local database and fixed dates.

`VulnDB` writes `ID/<id>.json` with each file's bytes; `index/modules.json`, a JSON list with one
object for each module that an advisory's `affected` names, sorted by path:
`{"path": <module>, "vulns": [{"id": <id>, "modified": <modified>, "fixed": <the last fixed event of
that module's ranges, left out when none>}]}`, the vulns in file order; and `index/db.json`,
`{"modified": <the latest modified of all>}`. govulncheck read the index laid out this way without
complaint (H8, point 8). Not tried: the index with a `fixed` that is not the
highest; govulncheck's filter on it has no effect (H5, Surprise 17, read).

The advisories (made up, in the shape of H5's database files):

`testdata/vulndb/default/GO-2026-0201.json`:

```json
{
  "schema_version": "1.3.1",
  "id": "GO-2026-0201",
  "modified": "2026-01-05T00:00:00Z",
  "published": "2026-01-05T00:00:00Z",
  "summary": "Made-up flaw in Parse of example.com/parser",
  "details": "A made-up advisory of gofloor's tests: Parse is vulnerable before v1.4.1.",
  "affected": [
    {
      "package": {"name": "example.com/parser", "ecosystem": "Go"},
      "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.4.1"}]}],
      "ecosystem_specific": {"imports": [{"path": "example.com/parser", "symbols": ["Parse"]}]}
    }
  ]
}
```

`testdata/vulndb/variants/` holds five more, each the same shape but for the fields named:

| File | `published` | ranges' events | imports |
| --- | --- | --- | --- |
| `GO-2026-0202.json` (inside its grace period) | `2026-11-10T00:00:00Z` | introduced `0`, fixed `1.4.1` | `example.com/parser`, `Parse` |
| `GO-2026-0203.json` (no published fix) | `2026-11-01T00:00:00Z` | introduced `0` | `example.com/parser`, `Parse` |
| `GO-2026-0204.json` (no publication date) | absent | introduced `0`, fixed `1.4.1` | `example.com/parser`, `Parse` |
| `GO-2026-0205.json` (the standard library; `package.name` `stdlib`) | `2026-06-01T00:00:00Z` | introduced `0`, fixed `1.26.50`, introduced `1.27.0-0`, fixed `1.27.50` | `strings`, `ToTitle` |
| `GO-2026-0206.json` (only the module is in the build) | `2026-11-19T00:00:00Z` | introduced `0`, fixed `1.4.1` | `example.com/parser/extra`, `Run` |

`modified` equals `published`, or `2026-11-01T00:00:00Z` where there is none; `summary` and
`details` name the case. No advisory covers `example.com/harmless`, which `compromised`'s fixture
calls, and the default database has none for the standard library, which is in every module's graph
(G29).

The dependency and the fixture, made up; tried through the Go command and govulncheck (H8, points
3 and 8: `go mod verify` holds the `go.sum` hashes, and govulncheck finds GO-2026-0201 at the three
levels with the call site `load.go:9`):

`testdata/modproxy/example.com/parser/v1.4.0/go.mod`:

```
module example.com/parser

go 1.26.0
```

`testdata/modproxy/example.com/parser/v1.4.0/parser.go`:

```go
// Package parser is the dependency of gofloor's fixture for the row vulnerabilities: the
// module that the advisory of the suite's vulnerability database names.
package parser

import "strings"

// Parse returns the fields of line.
func Parse(line string) []string {
	return strings.Fields(line)
}
```

`testdata/fixtures/vulnerabilities/go.mod`:

```
module example.com/vulnerable

go 1.26.0

require example.com/parser v1.4.0
```

`testdata/fixtures/vulnerabilities/go.sum`, worked out by the rule of `go.sum`'s `h1:` hash that
`floortest`'s `hash1` holds (checked by script against `compromised`'s `go.sum`), and held by the
test below:

```
example.com/parser v1.4.0 h1:wJuZjgGirwrPTroNaVqQWhfLdstfDhkmaa2VP0+Imgs=
example.com/parser v1.4.0/go.mod h1:Ink8My+JBKsAIZm6me8FFPqNudd+PRqtiX3CTf5h7bY=
```

`testdata/fixtures/vulnerabilities/load.go`, at the module's root so that the expected text holds no
separator:

```go
// Package load reads records with example.com/parser, whose version has a known vulnerability in
// the suite's database.
package load

import "example.com/parser"

// Fields returns the fields of one record.
func Fields(record string) []string {
	return parser.Parse(record)
}
```

The row, between `nolintlint`'s last neighbour and `test`, as "The rows" gives it:

```json
{
      "rule": "vulnerabilities",
      "check": "vulnerabilities",
      "tool": "govulncheck",
      "defect_class": "a dependency or the standard library has a known vulnerability whose fix is published",
      "reason": "a published vulnerability is the first thing an attacker tries, and its fix is there to take.",
      "fix": "",
      "fixture": "testdata/fixtures/vulnerabilities",
      "expect": [
        "GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19",
        "Called from load.go:9",
        "Fix: go get example.com/parser@v1.4.1"
      ]
    }
```

`main` gives `vulnDB: checks.GoVulnDB` and `dates: checks.GoListDate`; `run` fills `Shared.VulnDB`,
`Shared.Now` (`inv.now`) and `Shared.Dates`. In the tests, Task 11's `testInvocation` also fills
`vulnDB: floortest.VulnDB(t, "default")` and `dates: testDates`, and its comment names both among
the seams it fills: "... the fixed clock, the built tools, the suite's default vulnerability
database and the fixed dates." So `runFloorIn`, `TestTheWayOutOfTheSpec` and the other tests built
on it get them:

```go
// testDates is the date lookup of every run in these tests: the dates of the fixed versions that the
// suite's databases name, and false for any other.
func testDates(_ context.Context, _ tools.Go, module, version string) (time.Time, bool) {
	at, ok := map[string]time.Time{
		"example.com/parser@v1.4.1":                         time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC),
		"golang.org/toolchain@v0.0.1-go1.26.50.linux-amd64": time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC),
		"golang.org/toolchain@v0.0.1-go1.27.50.linux-amd64": time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC),
	}[module+"@"+version]
	return at, ok
}

// runFloorDB runs floor as runFloor does, with db as the vulnerability database's address and dates
// as the date lookup.
func runFloorDB(t *testing.T, db string, dates checks.DateLookup, dir string, l *ledger.Ledger, env []string, args ...string) (int, string)
```

- [ ] **Step 1: Write the failing tests**

`internal/floortest/floortest_test.go`:
- `TestModuleProxy` wants `GONOSUMDB` `example.com/harmless,example.com/parser`.
- A new `TestTheVulnerabilitiesFixtureGoSum`, as `TestTheFixtureGoSumMatchesTheModuleProxy` is, for
  `example.com/parser` v1.4.0 (`go.mod`, `parser.go`) and `testdata/fixtures/vulnerabilities/go.sum`.
- A new `TestVulnDB`: `VulnDB(t, "variants", "GO-2026-0205.json")` is a `file` address whose folder
  holds `ID/GO-2026-0205.json` equal to the source, `index/modules.json` decoding to
  `[{"path":"stdlib","vulns":[{"id":"GO-2026-0205","modified":"2026-06-01T00:00:00Z","fixed":"1.27.50"}]}]`,
  and `index/db.json` decoding to `{"modified":"2026-06-01T00:00:00Z"}`.

`internal/ledger/ledger_test.go`: `TestEmbeddedParses`' rules end `..., vulnerabilities, test`: 37
rows. `internal/checks/registry_test.go`: `All` and the selections take `vulnerabilities` before
`test` (`[]string{"vulnerabilities"}` gives `build, vulnerabilities`). `cmd/floor/run_test.go`:
`valid` is `"Valid checks: tidy, compromised, build, lint, vulnerabilities, test\n"`;
`TestCheckOnTheCleanModule` also wants `"\nvulnerabilities   ok"`. `cmd/floor/proofs_test.go`:
`TestRefusals` and `TestAToolchainThatCannotBeHad` end
`Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test)`, and `TestRefusals`' loop over
names takes `vulnerabilities` too; `TestRowProofs` gives the module proxy's variables to every row
whose fixture holds a `go.sum`, not to `compromised` alone; `TestNestedModules`' `empty` block
gains `vulnerabilities   not run  0.0 s   no packages\n` before its `test` line.
`internal/checks/registry_test.go`: `TestRegistry`'s `Enabled` without `build` is
`tidy, compromised, lint, vulnerabilities, test`. `cmd/floor/compromised_test.go`:
`TestAGoLineBelow117WithTheSetting`'s last line is
`Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test)`.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/floortest/ ./internal/ledger/ ./internal/checks/ ./cmd/floor/`
Expected: FAIL: `undefined: VulnDB`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 14. Proof 1 of the row shows that the default database is read (an empty
`file://` folder is a clean pass, H5, section 6; G29). Every proof of every row now runs govulncheck
against the default database.

- [ ] **Step 5: Commit**

Message file: `Run vulnerabilities in every check, against a local database in the suite`, a blank
line, then `Error surface: none added.`

```
git add internal/floortest internal/ledger internal/checks/registry.go internal/checks/registry_test.go cmd/floor testdata/vulndb testdata/modproxy/example.com/parser testdata/fixtures/vulnerabilities
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 17: The variants of the database, and the gap's proof

**Files:**
- Create: `cmd/floor/vulnerabilities_test.go`

**Interfaces:**
- Consumes: Task 16's `runFloorDB`, `testDates`, `floortest.VulnDB`; plan 2's
  `floortest.RefusingAddress`.
- Produces: nothing new.

- [ ] **Step 1: Write the tests**

```go
// vulnFixture is the row's fixture with the module proxy, and its environment.
func vulnFixture(t *testing.T) (string, []string) {
	t.Helper()
	return floortest.Fixture(t, "vulnerabilities"), floortest.Env(t, floortest.ModuleProxy(t)...)
}

// TestTheVariantsOfTheDatabase are the variants of G29, each with a database of its own.
func TestTheVariantsOfTheDatabase(t *testing.T) {
	tests := []struct {
		name, record string
		code         int
		line, note   string
		want         []string
	}{
		{"inside its grace period", "GO-2026-0202.json", 0, "ok", "1 inside grace",
			[]string{"\n  GO-2026-0202  example.com/parser v1.4.0  warning  fails from 2026-11-24\n    Called from load.go:9\n    Fix: go get example.com/parser@v1.4.1\n"}},
		{"no published fix", "GO-2026-0203.json", 0, "ok", "1 with no published fix",
			[]string{"\n  GO-2026-0203  example.com/parser v1.4.0  no published fix\n    Called from load.go:9\n"}},
		{"no publication date", "GO-2026-0204.json", 2, "error", "an advisory has no publication date that gofloor can read",
			[]string{"\n  The advisory GO-2026-0204 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out.\n"}},
		{"only the module, under standard", "GO-2026-0206.json", 0, "ok", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir, env := vulnFixture(t)
			code, out := runFloorDB(t, floortest.VulnDB(t, "variants", tt.record), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
			o, note := outcome(t, out, "vulnerabilities")
			if code != tt.code || o != tt.line || note != tt.note {
				t.Fatalf("code %d, output:\n%s", code, out)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q", w)
				}
			}
		})
	}
}

// TestStrictCountsTheModuleWithNoGrace: under strict an advisory whose module alone is in the build
// counts and fails on the day it is published (6.1).
func TestStrictCountsTheModuleWithNoGrace(t *testing.T) {
	dir, env := vulnFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "strict"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	code, out := runFloorDB(t, floortest.VulnDB(t, "variants", "GO-2026-0206.json"), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	want := fmt.Sprintf("\n    GO-2026-0206  example.com/parser v1.4.0  FAIL  past grace since 2026-11-19\n      Required at go.mod:%d\n      Fix: go get example.com/parser@v1.4.1\n",
		repo.RequireLine(data, "example.com/parser"))
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}

// TestAStandardLibraryAdvisory: the fix is a toolchain line, and its date is read from the
// toolchain's module (6.2, rules 2 and 4).
func TestAStandardLibraryAdvisory(t *testing.T) {
	tc := floortest.Toolchain(t)
	minor, _, _ := strings.Cut(strings.TrimPrefix(tc, "go1."), ".")
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":   "module example.com/title\n\n" + goLines(t),
		"title.go": "// Package title writes titles.\npackage title\n\nimport \"strings\"\n\n// Of returns s in title case.\nfunc Of(s string) string {\n\treturn strings.ToTitle(s)\n}\n",
	})
	code, out := runFloorDB(t, floortest.VulnDB(t, "variants", "GO-2026-0205.json"), testDates, dir, ledger.Embedded(), floortest.Env(t), "check", "vulnerabilities")
	want := "\n    GO-2026-0205  stdlib v" + strings.TrimPrefix(tc, "go") + "  FAIL  past grace since 2026-06-15\n      Called from title.go:8\n      Fix: go get toolchain@go1." + minor + ".50\n"
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}

// TestAFixedVersionWhoseDateCannotBeRead: the clock starts at the publication, and the line says so
// (6.2, rule 2).
func TestAFixedVersionWhoseDateCannotBeRead(t *testing.T) {
	dir, env := vulnFixture(t)
	none := func(context.Context, tools.Go, string, string) (time.Time, bool) { return time.Time{}, false }
	code, out := runFloorDB(t, floortest.VulnDB(t, "default"), none, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	if code != 1 || !strings.Contains(out, "\n      The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 could not be read.\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestACallInAnExternalTestPackage: with -test govulncheck reads an external test package, so a call
// that only lib_test.go makes is a called finding, and it fails under standard (6.2, rule 5; W20).
func TestACallInAnExternalTestPackage(t *testing.T) {
	fixture, env := vulnFixture(t)
	sum, err := os.ReadFile(filepath.Join(fixture, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":      "module example.com/lib\n\n" + goLines(t) + "\nrequire example.com/parser v1.4.0\n",
		"go.sum":      string(sum),
		"lib.go":      "// Package lib holds nothing that calls the parser.\npackage lib\n\n// Name is the package's name.\nconst Name = \"lib\"\n",
		"lib_test.go": "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/parser\"\n)\n\nfunc TestParse(t *testing.T) {\n\tif len(parser.Parse(\"a b\")) != 2 {\n\t\tt.Fatal(\"want two fields\")\n\t}\n}\n",
	})
	code, out := runFloorDB(t, floortest.VulnDB(t, "default"), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	o, _ := outcome(t, out, "vulnerabilities")
	if code != 1 || o != "FAIL" || !strings.Contains(out, "\n    GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19\n      Called from lib_test.go:10\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheDatabasesGapIsNamed is the gap's proof of 9.3 (G30): the real address, which the test takes
// from checks.GoVulnDB, made unreachable by a local proxy address that refuses.
func TestTheDatabasesGapIsNamed(t *testing.T) {
	proxy := floortest.RefusingAddress(t)
	for _, ci := range []bool{false, true} {
		env := floortest.Env(t, "HTTPS_PROXY="+proxy, "https_proxy="+proxy, "NO_PROXY=", "no_proxy=")
		if ci {
			env = append(env, "CI=true")
		}
		code, out := runFloorDB(t, checks.GoVulnDB, testDates, floortest.Fixture(t, "clean"), ledger.Embedded(), env, "check", "vulnerabilities")
		o, note := outcome(t, out, "vulnerabilities")
		if o != "gap" || note != "the vulnerability database could not be reached" ||
			!strings.Contains(out, "\nNot verified on this host\n  vulnerabilities: the Go vulnerability database could not be reached, so no advisory was checked\n") ||
			!strings.Contains(out, "\n    govulncheck: fetching vulnerabilities: Get \""+checks.GoVulnDB+"/index/modules.json.gz\": proxyconnect tcp: ") {
			t.Fatalf("CI %v: code %d, output:\n%s", ci, code, out)
		}
		if want := map[bool]int{false: 0, true: 2}[ci]; code != want {
			t.Errorf("CI %v: code %d, want %d", ci, code, want)
		}
	}
}
```

Tried under both toolchains (H8, point 8): Task 14's reading and Task 15's judgement, applied to
govulncheck's real streams for the fixture and each database of these tests, give every expected
text above but `TestACallInAnExternalTestPackage`'s (`Called from load.go:9`, `title.go:8`); the
test code itself was not run.

Not tried with this module: `TestACallInAnExternalTestPackage`; the form, a call made only by an
external test package, was tried (H5, section 5). Line 10 of its `lib_test.go` holds the call.

Tried (H8, point 6): with `HTTPS_PROXY` and `https_proxy` set to `RefusingAddress`'s `https` form
and `NO_PROXY` and `no_proxy` empty, govulncheck given the real address exits with 1 and prints
`govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": proxyconnect tcp: dial tcp 127.0.0.1:<port>: connect: connection refused`,
also with `CI=true`; the request went to the proxy and nowhere else.

- [ ] **Step 2: Run the tests**

Run: `go test ./cmd/floor/ -run 'TestTheVariantsOfTheDatabase|TestStrictCountsTheModuleWithNoGrace|TestAStandardLibraryAdvisory|TestAFixedVersionWhoseDateCannotBeRead|TestACallInAnExternalTestPackage|TestTheDatabasesGapIsNamed'`
Expected: PASS. The tests prove code that Tasks 14 to 16 built; a failure is a defect of those
tasks, fixed there and named in the commit body.

- [ ] **Step 3: Run the whole suite in its three forms**

Expected: as in Task 14.

- [ ] **Step 4: Commit**

Message file: `Prove the variants of the vulnerability database and the gap of the Go database`, a
blank line, then `Error surface: none added.`

```
git add cmd/floor/vulnerabilities_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
