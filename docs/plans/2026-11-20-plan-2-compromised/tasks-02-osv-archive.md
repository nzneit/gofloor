# Tasks 3 and 4: records and the zip; the judgement of a module's dependencies

Read `README.md` first. Spec: 6.4 "The reading" (lines 731 to 752), "Which records count" (lines
753 to 758), "Failing closed" (lines 759 to 799), "Rule" (lines 911 to 917); section 16, lines 2087
to 2092, 2212 to 2233. Trials: T4 and T5 of `plan-2-trials.md`; trial C in
`verify-round5-versions.md`, question 4.

### Task 3: Which records count, and reading every member of the archive

**Files:**
- Create: `internal/osv/record.go`, `internal/osv/zip.go`
- Create: `internal/floortest/archive.go`
- Test: `internal/osv/record_test.go`, `internal/osv/zip_test.go`, `internal/floortest/floortest_test.go`

**Interfaces:**
- Consumes: nothing of earlier tasks.
- Produces: `type record struct { member, problem, id string; entries []goEntry }`
  One member of the archive that matters to a run: member is its name in the
  zip. problem, when set, says why gofloor cannot read it, in the words of
  "Fixed texts", and the record concerns every module. Otherwise the record
  counts: id is its MAL- identifier, entries its Go entries.
- Produces: `type goEntry struct { module string; ranges, versions json.RawMessage }`
  One entry of a record for the Go ecosystem: the module it names and its two
  fields as the record gives them, nil when absent; decoded only when a module
  of the run requires that module (C4, step 6).
- Produces: `type counted struct { raw json.RawMessage; n int }`
  One field of a record as the record gives it: raw its value, n the number
  of the record's keys that encoding/json matched to the field, so that a key
  given twice is told from one given once (P13).
- Produces: `func readRecord(member string, data []byte) (record, bool)`
  Reads one member by the steps of C4. False means the member is a record that
  does not count, or a withdrawn one, and is ignored whole; a member that is
  not valid JSON is a record with a problem, never ignored.
- Produces: `func readArchive(r io.ReaderAt, size int64) ([]record, error)`
  Reads every member of the zip in r, in the zip's order, to its end, and keeps
  the records readRecord does not ignore. The error, which names the member
  when there is one, says the zip cannot be read: not a zip, a size or checksum
  that does not match, a stated CRC-32 that differs from the bytes read (B5).
- Produces: `func readArchiveFile(path string) (recs []record, opened bool, err error)`
  The records of the archive file at path that matter to a run, or why the
  zip cannot be read; the file is closed before it returns. opened is false
  when the file could not be opened; err then wraps the system's error, so
  that a missing file is fs.ErrNotExist.
- Produces: `type Member struct { Name string; Data []byte; Damaged, ZeroCRC bool }`
  (in `internal/floortest`) One member of an archive a test writes: its name,
  its bytes; Damaged has one byte of the stored bytes changed after the CRC-32
  of Data is stated; ZeroCRC states a CRC-32 of 0 for the true bytes.
- Produces: `func WriteArchive(t testing.TB, path string, members []Member)`
  (in `internal/floortest`) Writes members, in order, as a zip at path, each
  stored uncompressed with its CRC-32 and sizes in its header and no data
  descriptor, the way trial T5 made its cases. Fails t on an error.

- [ ] **Step 1: Write the failing tests**

`internal/floortest/floortest_test.go`, add:

```go
// TestWriteArchive: the archive reads back in order; a damaged member gives zip.ErrChecksum with its
// bytes, as T5 saw; a member that states a CRC-32 of 0 has no data descriptor and reads with no
// error, the case archive/zip leaves unchecked (T5, 5.2).
func TestWriteArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "all.zip")
	data := []byte(`{"id":"MAL-2026-0001"}`)
	WriteArchive(t, path, []Member{{Name: "a.json", Data: data}, {Name: "b.json", Data: data, Damaged: true}, {Name: "c.json", Data: data, ZeroCRC: true}})
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 3 || z.File[0].Name != "a.json" || z.File[1].Name != "b.json" || z.File[2].Name != "c.json" {
		t.Fatalf("members = %v", z.File)
	}
	read := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}
	if got, err := read(z.File[0]); err != nil || !bytes.Equal(got, data) {
		t.Errorf("a.json: %q, %v", got, err)
	}
	if got, err := read(z.File[1]); !errors.Is(err, zip.ErrChecksum) || len(got) != len(data) || bytes.Equal(got, data) {
		t.Errorf("b.json: %q, %v; want changed bytes and zip.ErrChecksum", got, err)
	}
	c := z.File[2]
	if got, err := read(c); err != nil || !bytes.Equal(got, data) || c.CRC32 != 0 || c.Flags&0x8 != 0 {
		t.Errorf("c.json: %q, %v, CRC-32 %08x, flags %#x", got, err, c.CRC32, c.Flags)
	}
}
```

`internal/osv/record_test.go`:

```go
package osv

import (
	"slices"
	"testing"
)

// harmlessEntry is an affected list with one Go entry for example.com/harmless.
const harmlessEntry = `[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}]}]`

// TestReadRecord holds the steps of C4, in order; each row marked P6 or P13 is a decision for the
// maintainer. The rows of repeated keys are plan-2-review-trials.md, trial 4, "What each reading
// catches", column (c).
func TestReadRecord(t *testing.T) {
	tests := []struct {
		name, data string
		counts     bool     // readRecord's bool
		problem    string   // "" for a record gofloor can read
		id         string   // for a record that counts
		modules    []string // its Go entries' modules
	}{
		{"cut short", `{"id":"MAL-1",`, true, "is not valid JSON", "", nil},
		{"empty", ``, true, "is not valid JSON", "", nil},
		{"text after the value", `{"id":"MAL-1"} x`, true, "is not valid JSON", "", nil},
		{"a list", `[1]`, true, "is not a JSON object", "", nil},
		{"a string", `"MAL-1"`, true, "is not a JSON object", "", nil},
		{"null", `null`, true, "is not a JSON object", "", nil},
		{"id twice (P13)", `{"id":"MAL-1","id":"GO-1"}`, true, `has the key "id" more than once`, "", nil},
		{"id, then Id (P13)", `{"id":"MAL-1","Id":"GO-2"}`, true, `has the key "id" more than once`, "", nil},
		{"aliases, then Aliases (P13)", `{"id":"GO-1","aliases":["MAL-1"],"Aliases":[]}`, true, `has the key "aliases" more than once`, "", nil},
		{"a lone ID (P13)", `{"ID":"MAL-1","affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"a key gofloor does not read, twice (P13)", `{"id":"MAL-1","summary":"a","summary":"b"}`, true, "", "MAL-1", nil},
		{"no id (P6)", `{}`, true, "has no id", "", nil},
		{"null id (P6)", `{"id":null}`, true, "has no id", "", nil},
		{"id a number", `{"id":5}`, true, "has an id that is not a string", "", nil},
		{"aliases a string", `{"id":"GO-1","aliases":"MAL-1"}`, true, "has aliases that are not a list of strings", "", nil},
		{"aliases holding null", `{"id":"GO-1","aliases":[null]}`, true, "has aliases that are not a list of strings", "", nil},
		{"aliases null (P6)", `{"id":"GO-1","aliases":null}`, false, "", "", nil},
		{"not MAL-", `{"id":"GO-1","affected":"x"}`, false, "", "", nil},
		{"MAL- under related only", `{"id":"GO-1","related":["MAL-8"],"affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"MAL- by id", `{"id":"MAL-1","affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"MAL- by alias", `{"id":"GO-1","aliases":["MAL-7"],"affected":` + harmlessEntry + `}`, true, "", "MAL-7", []string{"example.com/harmless"}},
		{"the first MAL- alias", `{"id":"GO-1","aliases":["GHSA-x","MAL-2","MAL-3"]}`, true, "", "MAL-2", nil},
		{"id wins over an alias", `{"id":"MAL-1","aliases":["MAL-2"]}`, true, "", "MAL-1", nil},
		{"withdrawn", `{"id":"MAL-1","withdrawn":"2026-11-01T00:00:00Z","affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"withdrawn in the future (P6)", `{"id":"MAL-1","withdrawn":"2099-01-01T00:00:00Z","affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"withdrawn null", `{"id":"MAL-1","withdrawn":null}`, true, "", "MAL-1", nil},
		{"withdrawn not a time (P6)", `{"id":"MAL-1","withdrawn":"yesterday"}`, true, "has a withdrawn value that is not an RFC 3339 time", "", nil},
		{"withdrawn a number (P6)", `{"id":"MAL-1","withdrawn":5}`, true, "has a withdrawn value that is not an RFC 3339 time", "", nil},
		{"withdrawn not a time, not counting", `{"id":"GO-1","withdrawn":"yesterday"}`, false, "", "", nil},
		{"withdrawn null, then Withdrawn a time (P13)", `{"id":"MAL-1","withdrawn":null,"Withdrawn":"2026-11-01T00:00:00Z"}`, true, `has the key "withdrawn" more than once`, "", nil},
		{"affected twice (P13)", `{"id":"MAL-1","affected":` + harmlessEntry + `,"affected":[]}`, true, `has the key "affected" more than once`, "", nil},
		{"affected twice, not counting (P13)", `{"id":"GO-1","affected":[],"affected":[]}`, false, "", "", nil},
		{"affected absent (P6)", `{"id":"MAL-1"}`, true, "", "MAL-1", nil},
		{"affected null (P6)", `{"id":"MAL-1","affected":null}`, true, "", "MAL-1", nil},
		{"affected empty (P6)", `{"id":"MAL-1","affected":[]}`, true, "", "MAL-1", nil},
		{"affected an object", `{"id":"MAL-1","affected":{"package":{}}}`, true, "has an affected value that is not a list", "", nil},
		{"an entry not an object", `{"id":"MAL-1","affected":["x"]}`, true, "has an affected entry that is not an object", "", nil},
		{"an entry null", `{"id":"MAL-1","affected":[null]}`, true, "has an affected entry that is not an object", "", nil},
		{"an entry with package, then Package (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"Package":{"ecosystem":"Go","name":"example.com/other"}}]}`, true, `has the key "package" more than once`, "", nil},
		{"an entry with ranges, then Ranges (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}],"Ranges":[]}]}`, true, `has the key "ranges" more than once`, "", nil},
		{"a package with name, then Name (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless","Name":"example.com/other"}}]}`, true, `has the key "name" more than once`, "", nil},
		{"a package with ecosystem, then Ecosystem (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","Ecosystem":"npm","name":"example.com/harmless"}}]}`, true, `has the key "ecosystem" more than once`, "", nil},
		{"an entry with no package (P6)", `{"id":"MAL-1","affected":[{}]}`, true, "", "MAL-1", nil},
		{"package null (P6)", `{"id":"MAL-1","affected":[{"package":null}]}`, true, "", "MAL-1", nil},
		{"package a string", `{"id":"MAL-1","affected":[{"package":"Go"}]}`, true, "has an affected package that is not an object", "", nil},
		{"no ecosystem", `{"id":"MAL-1","affected":[{"package":{"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"ecosystem a number", `{"id":"MAL-1","affected":[{"package":{"ecosystem":7,"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"ecosystem null", `{"id":"MAL-1","affected":[{"package":{"ecosystem":null,"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"another ecosystem, name not read", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"npm","name":5}}]}`, true, "", "MAL-1", nil},
		{"Go is the exact string", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"go","name":"x"}}]}`, true, "", "MAL-1", nil},
		{"Go entry with no name", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go"}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"Go entry, name a number", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":5}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"Go entry, name null", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":null}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"ranges kept raw", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":"x"}]}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"unknown fields ignored", `{"id":"MAL-1","database_specific":{"deep":[1,2]},"affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
	}
	for _, tt := range tests {
		r, counts := readRecord("m.json", []byte(tt.data))
		var modules []string
		for _, e := range r.entries {
			modules = append(modules, e.module)
		}
		if counts != tt.counts || r.problem != tt.problem || (counts && r.member != "m.json") ||
			(tt.problem == "" && r.id != tt.id) || !slices.Equal(modules, tt.modules) {
			t.Errorf("%s: readRecord = %+v, %v; want counts %v, problem %q, id %q, modules %q", tt.name, r, counts, tt.counts, tt.problem, tt.id, tt.modules)
		}
	}
	r, _ := readRecord("m.json", []byte(`{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"a"},"ranges":[1],"versions":["1.0.0"]}]}`))
	if string(r.entries[0].ranges) != "[1]" || string(r.entries[0].versions) != `["1.0.0"]` {
		t.Errorf("raw fields = %s, %s", r.entries[0].ranges, r.entries[0].versions)
	}
}
```

`internal/osv/zip_test.go`:

```go
package osv

import (
	"archive/zip"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// writeArchive writes members as a zip in a new temporary folder and returns its path.
func writeArchive(t *testing.T, members ...floortest.Member) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "all.zip")
	floortest.WriteArchive(t, path, members)
	return path
}

const madeUp = `{"id":"MAL-2026-0001","affected":` + harmlessEntry + `}`

// TestReadArchiveReadsEveryMember: a member whose name does not end in .json is read like any other
// record (6.4, lines 749 to 750); a record that does not count is dropped.
func TestReadArchiveReadsEveryMember(t *testing.T) {
	path := writeArchive(t,
		floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp)},
		floortest.Member{Name: "GO-2026-0100.json", Data: []byte(`{"id":"GO-2026-0100"}`)},
		floortest.Member{Name: "notes.txt", Data: []byte("not a record")})
	recs, opened, err := readArchiveFile(path)
	if err != nil || !opened || len(recs) != 2 {
		t.Fatalf("readArchiveFile = %+v, %v, %v", recs, opened, err)
	}
	if recs[0].id != "MAL-2026-0001" || recs[1].member != "notes.txt" || recs[1].problem != "is not valid JSON" {
		t.Errorf("records = %+v", recs)
	}
}

// TestReadArchiveRefusesADamagedMember: a checksum error fails the reading, names the member, and
// the member's bytes, which io.ReadAll returns with the error (T5), are not used (B5).
func TestReadArchiveRefusesADamagedMember(t *testing.T) {
	path := writeArchive(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), Damaged: true})
	recs, opened, err := readArchiveFile(path)
	if !opened || !errors.Is(err, zip.ErrChecksum) || !strings.Contains(err.Error(), "MAL-2026-0001.json") || recs != nil {
		t.Fatalf("readArchiveFile = %+v, %v, %v", recs, opened, err)
	}
}

// TestReadArchiveChecksAStatedCRCOfZero: archive/zip reads such a member with no error (T5, 5.2);
// gofloor's own comparison fails it (B5, P5).
func TestReadArchiveChecksAStatedCRCOfZero(t *testing.T) {
	path := writeArchive(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), ZeroCRC: true})
	if recs, _, err := readArchiveFile(path); !errors.Is(err, zip.ErrChecksum) || !strings.Contains(err.Error(), "MAL-2026-0001.json") || recs != nil {
		t.Fatalf("readArchiveFile = %+v, %v", recs, err)
	}
}

func TestReadArchiveRefusesWhatIsNotAnArchive(t *testing.T) {
	good := writeArchive(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp)})
	whole, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"text": []byte("not a zip"), "empty": nil, "truncated": whole[:len(whole)/2]} {
		path := filepath.Join(t.TempDir(), "all.zip")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, opened, err := readArchiveFile(path); !opened || !errors.Is(err, zip.ErrFormat) {
			t.Errorf("%s: opened %v, err %v; want zip.ErrFormat", name, opened, err)
		}
	}
}

// TestReadArchiveReadsAMemberWithAnInsecureName: under GODEBUG=zipinsecurepath=0, zip.NewReader
// returns zip.ErrInsecurePath, with a usable reader, for a member named ../x.json (tried by the
// controller of this plan on go1.26.0 and go1.27.3); a member's name is only printed, so the
// record is read and no error is returned.
func TestReadArchiveReadsAMemberWithAnInsecureName(t *testing.T) {
	t.Setenv("GODEBUG", "zipinsecurepath=0")
	path := writeArchive(t, floortest.Member{Name: "../x.json", Data: []byte(madeUp)})
	recs, opened, err := readArchiveFile(path)
	if err != nil || !opened || len(recs) != 1 || recs[0].member != "../x.json" || recs[0].id != "MAL-2026-0001" {
		t.Fatalf("readArchiveFile = %+v, %v, %v", recs, opened, err)
	}
}

func TestReadArchiveFileThatIsMissing(t *testing.T) {
	if _, opened, err := readArchiveFile(filepath.Join(t.TempDir(), "all.zip")); opened || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("opened %v, err %v", opened, err)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/osv/ ./internal/floortest/`
Expected: FAIL, `undefined: readRecord` and `undefined: WriteArchive`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`WriteArchive` (`internal/floortest/archive.go`) writes each member with `zip.Writer.CreateRaw`,
`Method: zip.Store`, `CompressedSize64` and `UncompressedSize64` the length of `Data`, `Flags` 0,
and `CRC32` the `crc32.ChecksumIEEE` of `Data`, or 0 for `ZeroCRC`; for `Damaged` it writes `Data`
with its first byte's lowest bit flipped (T5: `CreateHeader` always sets the data-descriptor flag,
so `CreateRaw` is the way; its control with a wrong CRC-32 gave `zip: checksum error`).

`readRecord` (`internal/osv/record.go`) makes one `json.Unmarshal` of the member into
`struct{ ID, Aliases, Withdrawn, Affected counted }`. `counted` is an unexported type that keeps
the raw value and counts the calls of its `UnmarshalJSON`, one for each key that `encoding/json`
matches to the field, `null` included (plan-2-review-trials.md, trial 4, mode `counted`, both
toolchains; about 20 lines). A key matches a field as `encoding/json` matches it: in any ASCII
case, and through the runes U+017F and U+212A (trial 4); so a lone key in another case, such as
`ID`, is read as that field, and two keys that match one field are a repeated key (P13). A
`*json.SyntaxError` is step 1, `is not valid JSON`; a `*json.UnmarshalTypeError` is a top level
that is not an object, `is not a JSON object` (both tried for this plan on go1.26.0 and go1.27.3;
no separate `json.Valid`, B4). A top level that is `null` decodes with no error (trial 4), so it
is checked apart: `is not a JSON object`. Then: `id` or `aliases` counted more than once is
`has the key "<name>" more than once`, for every record, since gofloor cannot tell whether it
counts. A field counted once whose value is `null`, or counted none, is absent. Then, in the order
of C4 and with the problems of "Fixed texts": `id` must be a string (step 2); `aliases`, when
present, a list each of whose elements is a JSON string, `null` not being one (step 2); the record
counts when `id` or an alias begins with `MAL-`, and the identifier is `id` when it does, else the
first such alias (step 3); a record that does not count is ignored, and readRecord returns the
zero record with false; in a record that counts, `withdrawn` or `affected` counted more than once
is `has the key "<name>" more than once`; `withdrawn`, when present, must be a string that
`time.Parse(time.RFC3339, ...)` reads, and then the record is ignored (step 4); `affected` is
decoded a second time, only for a record that counts, into `[]json.RawMessage`; each entry, which
must be an object and not `null` (`has an affected entry that is not an object`), into
`struct{ Package, Ranges, Versions counted }`, a present `package` into
`struct{ Ecosystem, Name counted }`, the ecosystem into a string, and for the exact string `Go`
the name into a string (step 5); an `ecosystem`, or a Go entry's `name`, that is absent or `null`
is not a string (`null` decodes into a string with no error, plan-2-recheck.md, trial T-C, so it
is checked apart). An entry's `package`, `ranges` or `versions`, or a package's
`ecosystem` or `name`, counted more than once is `has the key "<name>" more than once`. `<name>`
is the lower-case field name. `ranges` and `versions` are kept raw (step 6). A record with a
problem has no entries. A member that is not valid JSON is never ignored, whatever its name.

`readArchive` (`internal/osv/zip.go`): `zip.NewReader(r, size)`; its `zip.ErrInsecurePath`, which
it returns only under `GODEBUG=zipinsecurepath=0` and with a usable reader (`go doc
archive/zip.NewReader`), is not an error, since a member's name is only printed. For each file in
order: `Open`, `io.ReadAll`, `Close`; an error from `Open` or the read fails the reading as
`<member>: <error>`, and the bytes are dropped; then `crc32.ChecksumIEEE` of the bytes must equal
the file's `CRC32`, else `<member>: zip: checksum error` wrapping `zip.ErrChecksum`; then
`readRecord`. `readArchiveFile`: `os.Open`, `Stat` for the size, `readArchive`, `Close`.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Read every member of the OSV archive and tell the records that count from the ones gofloor cannot read`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A member that is not valid JSON or not an object; a record whose id or aliases cannot be read or are given by more than one key; in a record that counts, a withdrawn, an affected, an entry or a package that cannot be read or has a key given twice | aggregate | one kind of record: a record with its problem text, kept beside the records that count | `TestReadRecord` |
| A zip that cannot be read, a member with a checksum or size error, a stated CRC-32 that differs from the bytes | aggregate | one error of readArchive, naming the member; no record of that zip is returned | `TestReadArchiveRefusesADamagedMember`, `TestReadArchiveChecksAStatedCRCOfZero`, `TestReadArchiveRefusesWhatIsNotAnArchive` |
| zip.ErrInsecurePath | mask | a member's name is only printed, never used as a path, and the reader is usable | `TestReadArchiveReadsAMemberWithAnInsecureName` |
| A file that cannot be opened | expose | opened and fs.ErrNotExist let a caller tell a missing file from one it cannot open | `TestReadArchiveFileThatIsMissing` |

Handlers callers must write: 1 (a file that is missing or cannot be opened)
```

```
git add internal/osv/record.go internal/osv/zip.go internal/osv/record_test.go internal/osv/zip_test.go internal/floortest/archive.go internal/floortest/floortest_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 4: The judgement of one module's dependencies

**Files:**
- Create: `internal/osv/archive.go`
- Create: `internal/osv/testdata/trialc/MAL-0000-0001.json` to `MAL-0000-0004.json`
- Test: `internal/osv/archive_test.go`

**Interfaces:**
- Consumes: Task 2's `cover`, `describe`, `coverage`; Task 3's `record`, `readArchiveFile`,
  `floortest.WriteArchive`, `floortest.Member`.
- Produces: `type State int`
  What one run's loading gave: Ready (records to judge), Missing (no archive,
  and the refresh did not give one: the gap), CannotOpen and FailsReading (the
  archive in the cache folder cannot be opened, or fails the reading: error).
- Produces: `type Failure struct { Cause error; Proxy string; LastSuccess time.Time }`
  A refresh that failed in this run: why; the proxy its request used, as
  scheme, host and port, "" for none or when it failed before its first
  request; and the last successful refresh that the state file records, zero
  when it records none or a time later than the run's clock.
- Produces: `type Archive struct { State State; Address, Path string; Err error; Refresh *Failure; StateErr error }`
  One run's loading of the archive, whose records only Judge reads. Address
  is where it comes from; Path the archive file; Err why it cannot be opened
  or read; Refresh this run's failed refresh, nil when none failed; StateErr
  why the refresh time could not be written, nil when it was.
- Produces: `type Dep struct { Path, Version string }`
  One module version that a module's go.mod requires or replaces it with, the
  version with its "v", as go mod edit -json gives it.
- Produces: `type Report struct { ID, Member string; Every bool; Covers string }`
  One record that covers a dependency: its MAL- identifier, its member name,
  whether it covers every version, and what it covers as the record gives it
  (P10).
- Produces: `type Covered struct { Dep int; Reports []Report }`
  A dependency that records cover: its index in the deps given to Judge, and
  each record that covers it, in the archive's order, once per record.
- Produces: `type Held struct { Member string; Unreadable bool; Why string }`
  A record that keeps a module from a verdict: Unreadable when gofloor cannot
  read it, which concerns every module; else it holds a value gofloor does not
  know in an entry for one of the deps' modules. Why is the "Fixed texts" text.
- Produces: `type Verdict struct { Covered []Covered; Held []Held }`
  What the records say of one module: the dependencies they cover, in the order
  of deps, and the records that hold it up, in the archive's order.
- Produces: `func (a *Archive) Judge(deps []Dep) Verdict`
  Matches deps against the records of a Ready archive; empty for any other
  state. Module paths compare as exact strings. A record covers a dependency
  when one of its entries for that path covers its version; it holds the module
  up when it covers none of those deps that an entry of it leaves unknown.

- [ ] **Step 1: Write the trial's records and the failing tests**

The four records of trial C's made-up archive, as osv-scanner 2.7.1 was given them (copied from
`.superpowers/spec-review/evidence/round5-versions/cmp/testdata/trialc/all.zip`). Each file is one
line; `MAL-0000-0001.json`:

```json
{"schema_version":"1.7.3","id":"MAL-0000-0001","published":"2026-11-18T00:00:00Z","modified":"2026-11-18T00:00:00Z","summary":"Made-up report for example.invalid/harmless (Go)","details":"A made-up record for a local trial of version matching.","affected":[{"package":{"name":"example.invalid/harmless","ecosystem":"Go","purl":"pkg:golang/example.invalid/harmless"},"database_specific":{"source":"made up for a local trial"},"ranges":[{"type":"SEMVER","events":[{"introduced":"1.1.0"},{"fixed":"1.2.0"}]}]}]}
```

`MAL-0000-0002.json`:

```json
{"schema_version":"1.7.3","id":"MAL-0000-0002","published":"2026-11-18T00:00:00Z","modified":"2026-11-18T00:00:00Z","summary":"Made-up report for example.invalid/other (Go)","details":"A made-up record for a local trial of version matching.","affected":[{"package":{"name":"example.invalid/other","ecosystem":"Go","purl":"pkg:golang/example.invalid/other"},"database_specific":{"source":"made up for a local trial"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"last_affected":"2.0.0"}]}]}]}
```

`MAL-0000-0003.json`:

```json
{"schema_version":"1.7.3","id":"MAL-0000-0003","published":"2026-11-18T00:00:00Z","modified":"2026-11-18T00:00:00Z","summary":"Made-up report for example.invalid/listed (Go)","details":"A made-up record for a local trial of version matching.","affected":[{"package":{"name":"example.invalid/listed","ecosystem":"Go","purl":"pkg:golang/example.invalid/listed"},"database_specific":{"source":"made up for a local trial"},"versions":["1.0.0","1.3.0"]}]}
```

`MAL-0000-0004.json`:

```json
{"schema_version":"1.7.3","id":"MAL-0000-0004","published":"2026-11-18T00:00:00Z","modified":"2026-11-18T00:00:00Z","summary":"Made-up report for example.invalid/lastaff (Go)","details":"A made-up record for a local trial of version matching.","affected":[{"package":{"name":"example.invalid/lastaff","ecosystem":"Go","purl":"pkg:golang/example.invalid/lastaff"},"database_specific":{"source":"made up for a local trial"},"ranges":[{"type":"SEMVER","events":[{"introduced":"1.1.0"},{"last_affected":"1.2.0"}]}]}]}
```

`internal/osv/archive_test.go`:

```go
package osv

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// ready reads an archive of members and gives it as a Ready Archive.
func ready(t *testing.T, members ...floortest.Member) *Archive {
	t.Helper()
	recs, _, err := readArchiveFile(writeArchive(t, members...))
	if err != nil {
		t.Fatal(err)
	}
	return &Archive{State: Ready, records: recs}
}

// member gives a member named name holding data.
func member(name, data string) floortest.Member {
	return floortest.Member{Name: name, Data: []byte(data)}
}

// goRecord is a record with id, the extra top-level fields extra (each ending in a comma, or ""),
// and one Go entry for module with ranges.
func goRecord(id, extra, module, ranges string) string {
	return `{"id":"` + id + `",` + extra + `"affected":[{"package":{"ecosystem":"Go","name":"` + module + `"},"ranges":` + ranges + `}]}`
}

// TestJudgeTrialC: trial C's archive and its 15 go.mod versions give osv-scanner's answers
// (testdata/trialc/C-matrix.txt of the trial; the sixteenth, example.invalid/other v2.0.0, is
// refused by go mod edit -json, which Task 9 holds).
func TestJudgeTrialC(t *testing.T) {
	var members []floortest.Member
	for i := 1; i <= 4; i++ {
		name := "MAL-0000-000" + string(rune('0'+i)) + ".json"
		data, err := os.ReadFile(filepath.Join("testdata", "trialc", name))
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, floortest.Member{Name: name, Data: data})
	}
	a := ready(t, members...)
	tests := []struct{ path, version, id string }{
		{"example.invalid/harmless", "v1.0.0", ""},
		{"example.invalid/harmless", "v1.1.0", "MAL-0000-0001"},
		{"example.invalid/harmless", "v1.1.5", "MAL-0000-0001"},
		{"example.invalid/harmless", "v1.2.0", ""},
		{"example.invalid/other", "v1.0.0", "MAL-0000-0002"},
		{"example.invalid/other", "v2.0.0+incompatible", "MAL-0000-0002"},
		{"example.invalid/other", "v2.0.1+incompatible", ""},
		{"example.invalid/listed", "v1.0.0", "MAL-0000-0003"},
		{"example.invalid/listed", "v1.1.0", ""},
		{"example.invalid/listed", "v1.3.0", "MAL-0000-0003"},
		{"example.invalid/listed", "v1.3.1", ""},
		{"example.invalid/lastaff", "v1.0.0", ""},
		{"example.invalid/lastaff", "v1.1.0", "MAL-0000-0004"},
		{"example.invalid/lastaff", "v1.2.0", "MAL-0000-0004"},
		{"example.invalid/lastaff", "v1.2.1", ""},
	}
	for _, tt := range tests {
		v := a.Judge([]Dep{{tt.path, tt.version}})
		got := ""
		if len(v.Covered) == 1 && len(v.Covered[0].Reports) == 1 {
			got = v.Covered[0].Reports[0].ID
		}
		if got != tt.id || len(v.Held) != 0 || len(v.Covered) > 1 {
			t.Errorf("%s %s: %+v, want %q", tt.path, tt.version, v, tt.id)
		}
	}
}

func TestJudge(t *testing.T) {
	every := `[{"type":"SEMVER","events":[{"introduced":"0"}]}]`
	someVersions := `[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.1.0"}]}]`
	git := `[{"type":"GIT","events":[{"introduced":"0"}]}]`
	a := ready(t,
		member("MAL-2026-0000.json", `{"id":"MAL-2026-0000",`),
		member("MAL-2026-0001.json", goRecord("MAL-2026-0001", "", "example.com/harmless", someVersions)),
		member("GO-2026-0007.json", goRecord("GO-2026-0007", `"aliases":["MAL-2026-0001"],`, "example.com/harmless", every)),
		member("MAL-2026-0003.json", goRecord("MAL-2026-0003", "", "example.com/other", git)),
		member("MAL-2026-0004.json", goRecord("MAL-2026-0004", "", "example.com/fork", git)),
		member("MAL-2026-0005.json", `{"id":"MAL-2026-0005","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":`+git+`},{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":`+every+`}]}`))
	got := a.Judge([]Dep{{"example.com/harmless", "v1.0.0"}, {"example.com/fork", "v1.2.4"}, {"example.com/clean", "v1.0.0"}})
	want := Verdict{
		Covered: []Covered{{Dep: 0, Reports: []Report{
			{ID: "MAL-2026-0001", Member: "MAL-2026-0001.json", Every: false, Covers: "introduced 0, fixed 1.1.0"},
			{ID: "MAL-2026-0001", Member: "GO-2026-0007.json", Every: true, Covers: "introduced 0"},
			{ID: "MAL-2026-0005", Member: "MAL-2026-0005.json", Every: true, Covers: "introduced 0"},
		}}},
		Held: []Held{
			{Member: "MAL-2026-0000.json", Unreadable: true, Why: "is not valid JSON"},
			{Member: "MAL-2026-0004.json", Unreadable: false, Why: `holds a value this gofloor version does not know for example.com/fork: a range of type "GIT"`},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Judge =\n%+v\nwant\n%+v", got, want)
	}
	// An unreadable record concerns a module with no requirements too; an unknown value for a
	// module nobody requires concerns nobody.
	if v := a.Judge(nil); len(v.Covered) != 0 || !reflect.DeepEqual(v.Held, want.Held[:1]) {
		t.Errorf("Judge(nil) = %+v", v)
	}
	if v := (&Archive{State: FailsReading, records: a.records}).Judge([]Dep{{"example.com/harmless", "v1.0.0"}}); len(v.Covered)+len(v.Held) != 0 {
		t.Errorf("Judge on an archive that is not ready = %+v", v)
	}
}
```

The last record of `TestJudge` has two entries for one module: the first holds an unknown range
type, the second covers. The record covers the dependency and is not held (P18, within one record).

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/osv/ -run 'TestJudge'`
Expected: FAIL, `undefined: Archive`.

- [ ] **Step 3: Implement `internal/osv/archive.go`**, with the interface comments from the Interfaces
  block

`State`'s values, in order from 0: `Ready`, `Missing`, `CannotOpen`, `FailsReading`. `Archive` holds
its records in an unexported `records []record`. `Judge`: for each record in order, one with a
problem gives `Held{Member, true, problem}`; otherwise, for each dependency, the record's entries
whose module equals the dependency's path are evaluated with `cover`; the first that covers adds
`Report{ID, Member, every, text}` from `describe` of that entry to that dependency's `Covered`, and
the record is then done with that dependency; when none covers and one was unknown, the record is
held with `holds a value this gofloor version does not know for <module>: <detail>`, the first such
detail in the order of deps and entries, once per record.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Judge a module's dependencies against the records that count, naming each record that holds the module up`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| Judge on an archive that is not Ready | define-out | Judge reports what the records say; an archive that is not Ready holds none, so its verdict is empty | `TestJudge` |
| A record that holds a module up | expose | Verdict.Held lets a caller tell a module that a record keeps from a verdict from one the records clear | `TestJudge` |

Handlers callers must write: 1 (a module held up)
```

```
git add internal/osv/archive.go internal/osv/archive_test.go internal/osv/testdata/trialc
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
