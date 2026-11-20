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

// TestReadArchiveRefusesAnArchiveWithNoMember: a zip with no member is not an archive of
// records; read as one, it would pass every dependency (the controller's ruling on Task 3).
func TestReadArchiveRefusesAnArchiveWithNoMember(t *testing.T) {
	recs, opened, err := readArchiveFile(writeArchive(t))
	if !opened || err == nil || err.Error() != "the archive holds no record" || recs != nil {
		t.Fatalf("readArchiveFile = %v, %v, %v", recs, opened, err)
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
