package osv

import (
	"archive/zip"
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
)

// zipBytes writes members as a zip and returns its bytes.
func zipBytes(t *testing.T, members ...floortest.Member) []byte {
	t.Helper()
	b, err := os.ReadFile(writeArchive(t, members...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// googHash is the x-goog-hash value the server gives for b.
func googHash(b []byte) string {
	var sum [4]byte
	binary.BigEndian.PutUint32(sum[:], crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)))
	return "crc32c=" + base64.StdEncoding.EncodeToString(sum[:])
}

// origin is a test server for the archive. It serves body on GET; it gives headHash on HEAD and
// getHash on GET as x-goog-hash ("" for none); get, when set, answers GET in its place. It counts
// the requests of each method.
type origin struct {
	mu                sync.Mutex
	body              []byte
	headHash, getHash string
	get               http.HandlerFunc
	heads, gets       int
}

func (o *origin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	if r.Method == http.MethodHead {
		o.heads++
	} else {
		o.gets++
	}
	o.mu.Unlock()
	if r.Method == http.MethodGet && o.get != nil {
		o.get(w, r)
		return
	}
	hash := o.getHash
	if r.Method == http.MethodHead {
		hash = o.headHash
	}
	if hash != "" {
		w.Header().Set("x-goog-hash", hash)
	}
	if r.Method == http.MethodGet {
		_, _ = w.Write(o.body)
	}
}

// counts gives the requests the origin got, HEAD and GET.
func (o *origin) counts() (int, int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.heads, o.gets
}

// serve starts o on HTTPS and gives a Source for it: a cache folder of its own under a new
// temporary folder, the clock, and options that trust the server and shorten the limits to ones
// that no answer of a local server meets on a loaded machine.
func serve(t *testing.T, o *origin) Source {
	t.Helper()
	ts := httptest.NewUnstartedServer(o)
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	return Source{
		Dir: filepath.Join(t.TempDir(), "osv"), Address: ts.URL + "/Go/all.zip", UserAgent: "gofloor/test",
		Now:  func() time.Time { return clock },
		opts: clientOptions{headerTimeout: 5 * time.Second, idleTimeout: 5 * time.Second, totalTimeout: 30 * time.Second, roots: roots},
	}
}

// put writes data as s.Dir/all.zip and, when last is not zero, a state file naming it.
func put(t *testing.T, s Source, data []byte, last time.Time) {
	t.Helper()
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if data != nil {
		if err := os.WriteFile(filepath.Join(s.Dir, "all.zip"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !last.IsZero() {
		if err := writeState(s.Dir, last); err != nil {
			t.Fatal(err)
		}
	}
}

// noTemporaryFiles fails t when s.Dir holds a temporary file of either kind.
func noTemporaryFiles(t *testing.T, s Source) {
	t.Helper()
	for _, p := range []string{"all.zip.tmp-*", "state.json.tmp-*"} {
		if left, _ := filepath.Glob(filepath.Join(s.Dir, p)); len(left) != 0 {
			t.Errorf("temporary files left: %q", left)
		}
	}
}

var (
	reportA = floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp)}
	reportB = floortest.Member{Name: "MAL-2026-0002.json", Data: []byte(`{"id":"MAL-2026-0002","affected":[{"package":{"ecosystem":"Go","name":"example.com/typosquat"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}]}]}`)}
)

func TestLoadWithNoArchiveDownloadsIt(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, headHash: googHash(good), getHash: googHash(good)}
	s := serve(t, o)
	a := NewLoader(s).Load(context.Background())
	heads, gets := o.counts()
	if a.State != Ready || len(a.records) != 1 || a.Refresh != nil || a.StateErr != nil || heads != 0 || gets != 1 {
		t.Fatalf("Load = %+v, %d HEAD, %d GET", a, heads, gets)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Dir, "all.zip")); string(b) != string(good) {
		t.Error("all.zip is not the served archive")
	}
	if last, known := readState(filepath.Join(s.Dir, "state.json")); !known || !last.Equal(clock) {
		t.Errorf("state = %v, %v", last, known)
	}
	noTemporaryFiles(t, s)
}

// TestTheCacheFoldersGrantNothingToOthers: the folders a refresh makes, gofloor and osv, have mode
// 0700, whatever the umask lets through, since an archive placed there is trusted as it is.
func TestTheCacheFoldersGrantNothingToOthers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not keep a folder's Unix mode, so the bits for group and others cannot be read there")
	}
	good := zipBytes(t, reportA)
	s := serve(t, &origin{body: good, getHash: googHash(good)})
	s.Dir = filepath.Join(t.TempDir(), "gofloor", "osv")
	if a := NewLoader(s).Load(context.Background()); a.State != Ready {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
	for _, dir := range []string{filepath.Dir(s.Dir), s.Dir} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("%s has mode %v; want nothing for group and others", dir, perm)
		}
	}
}

func TestLoadWithAFreshStateMakesNoRequest(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good}
	s := serve(t, o)
	put(t, s, good, clock.Add(-time.Hour))
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || len(a.records) != 1 {
		t.Fatalf("Load = %+v", a)
	}
	if heads, gets := o.counts(); heads+gets != 0 {
		t.Errorf("%d HEAD, %d GET; want none", heads, gets)
	}
}

func TestLoadSendsOneHeadWhenTheArchiveIsUnchanged(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, headHash: googHash(good)}
	s := serve(t, o)
	put(t, s, good, clock.Add(-25*time.Hour))
	a := NewLoader(s).Load(context.Background())
	if heads, gets := o.counts(); a.State != Ready || heads != 1 || gets != 0 {
		t.Fatalf("Load = %+v, %d HEAD, %d GET", a, heads, gets)
	}
	if last, _ := readState(filepath.Join(s.Dir, "state.json")); !last.Equal(clock) {
		t.Errorf("state = %v, want the run's clock", last)
	}
}

// TestLoadDownloadsAChangedArchive covers a HEAD whose CRC-32C differs, a HEAD with none, and a HEAD
// with one gofloor cannot use, which counts as none (6.4, The requests).
func TestLoadDownloadsAChangedArchive(t *testing.T) {
	old, changed := zipBytes(t, reportA), zipBytes(t, reportA, reportB)
	for _, headHash := range []string{googHash(changed), "", "crc32c=AAAA"} {
		o := &origin{body: changed, headHash: headHash, getHash: googHash(changed)}
		s := serve(t, o)
		put(t, s, old, clock.Add(-25*time.Hour))
		a := NewLoader(s).Load(context.Background())
		if heads, gets := o.counts(); a.State != Ready || len(a.records) != 2 || heads != 1 || gets != 1 {
			t.Errorf("HEAD hash %q: Load = %+v, %d HEAD, %d GET", headHash, a, heads, gets)
		}
		noTemporaryFiles(t, s)
	}
}

// TestAFailedRefreshKeepsTheArchive: each failure of a refresh leaves the archive and the state
// file as they were, removes the temporary file, and is the Archive's Refresh; with no archive the
// State is Missing, the gap.
func TestAFailedRefreshKeepsTheArchive(t *testing.T) {
	good := zipBytes(t, reportA)
	notZip := []byte("<html>a captive portal</html>")
	damaged := zipBytes(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), Damaged: true})
	other := zipBytes(t, reportA, reportB)
	tests := []struct {
		name string
		get  http.HandlerFunc
		want string
	}{
		{"404", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, "answered 404 Not Found"},
		{"cut short", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100000")
			_, _ = w.Write(other[:len(other)/2])
		}, ""},
		{"gzip", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = w.Write(other)
		}, "Content-Encoding gzip"},
		{"not a zip", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-goog-hash", googHash(notZip))
			_, _ = w.Write(notZip)
		}, "the downloaded archive fails the reading"},
		{"a damaged member", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-goog-hash", googHash(damaged))
			_, _ = w.Write(damaged)
		}, "the downloaded archive fails the reading"},
		{"a body that differs from its header", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-goog-hash", googHash(good))
			_, _ = w.Write(other)
		}, "differs from the GET answer's"},
		{"a header gofloor cannot use", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-goog-hash", "crc32c=AAAA")
			_, _ = w.Write(other)
		}, "holds no CRC-32C gofloor can use"},
		{"a redirect", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://127.0.0.1:1/Go/all.zip", http.StatusFound)
		}, "answered 302 Found"},
		{"too long", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100000")
			for range 30 {
				if r.Context().Err() != nil {
					return
				}
				_, _ = w.Write([]byte("x"))
				flusher, ok := w.(http.Flusher)
				if !ok {
					t.Errorf("the test server's writer is not an http.Flusher")
					return
				}
				flusher.Flush()
				time.Sleep(100 * time.Millisecond)
			}
		}, "the refresh took longer than 2s"},
	}
	for _, tt := range tests {
		for _, withArchive := range []bool{true, false} {
			o := &origin{headHash: googHash(other), get: tt.get}
			s := serve(t, o)
			if tt.name == "too long" {
				// Only this row waits for the time limit; serve's own is long, so
				// that no other row meets it on a loaded machine.
				s.opts.totalTimeout = 2 * time.Second
			}
			stale := clock.Add(-25 * time.Hour)
			if withArchive {
				put(t, s, good, stale)
			}
			a := NewLoader(s).Load(context.Background())
			want := Missing
			if withArchive {
				want = Ready
			}
			if a.State != want || a.Refresh == nil || !strings.Contains(a.Refresh.Cause.Error(), tt.want) {
				t.Errorf("%s, archive %v: Load = %+v, refresh %+v", tt.name, withArchive, a, a.Refresh)
				continue
			}
			if withArchive {
				if b, _ := os.ReadFile(filepath.Join(s.Dir, "all.zip")); string(b) != string(good) {
					t.Errorf("%s: the archive changed", tt.name)
				}
				if last, _ := readState(filepath.Join(s.Dir, "state.json")); !last.Equal(stale) || !a.Refresh.LastSuccess.Equal(stale) {
					t.Errorf("%s: state %v, LastSuccess %v; want both %v", tt.name, last, a.Refresh.LastSuccess, stale)
				}
			} else if !a.Refresh.LastSuccess.IsZero() {
				t.Errorf("%s: LastSuccess %v with no state file", tt.name, a.Refresh.LastSuccess)
			}
			noTemporaryFiles(t, s)
		}
	}
}

// TestLoadRefreshesOnceWhenTheArchiveFailsTheReading: a fresh state does not stop the refresh of an
// archive that fails the reading (6.4, The reading; 14, point 8); a refresh that fails then
// leaves FailsReading.
func TestLoadRefreshesOnceWhenTheArchiveFailsTheReading(t *testing.T) {
	good := zipBytes(t, reportA)
	damaged := zipBytes(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), Damaged: true})
	o := &origin{body: good, headHash: googHash(good), getHash: googHash(good)}
	s := serve(t, o)
	put(t, s, damaged, clock)
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || len(a.records) != 1 {
		t.Fatalf("with a good server: Load = %+v", a)
	}
	o = &origin{get: func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) }, headHash: googHash(good)}
	s = serve(t, o)
	put(t, s, damaged, clock)
	a := NewLoader(s).Load(context.Background())
	if heads, gets := o.counts(); a.State != FailsReading || !errors.Is(a.Err, zip.ErrChecksum) || a.Refresh == nil || heads != 1 || gets != 1 {
		t.Fatalf("with a failing server: Load = %+v, %d HEAD, %d GET", a, heads, gets)
	}
}

// TestLoadRefreshesAtMostOnce: a due refresh that fails, then an archive that fails the reading,
// makes no second refresh (14, point 8: at most one refresh in a run).
func TestLoadRefreshesAtMostOnce(t *testing.T) {
	good := zipBytes(t, reportA)
	damaged := zipBytes(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), Damaged: true})
	o := &origin{get: func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) }, headHash: googHash(good)}
	s := serve(t, o)
	put(t, s, damaged, clock.Add(-25*time.Hour))
	a := NewLoader(s).Load(context.Background())
	if heads, gets := o.counts(); a.State != FailsReading || a.Refresh == nil || heads != 1 || gets != 1 {
		t.Fatalf("Load = %+v, %d HEAD, %d GET; want one of each", a, heads, gets)
	}
}

// TestARenameThatFailsKeepsTheState: the state file is written only once the archive is in place
// (6.4, The archive); here a folder that holds a file stands at all.zip, so the rename fails.
func TestARenameThatFailsKeepsTheState(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, getHash: googHash(good)}
	s := serve(t, o)
	stale := clock.Add(-25 * time.Hour)
	put(t, s, nil, stale)
	if err := os.MkdirAll(filepath.Join(s.Dir, "all.zip"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "all.zip", "inside"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := NewLoader(s).Load(context.Background())
	if _, gets := o.counts(); a.Refresh == nil || !strings.HasPrefix(a.Refresh.Cause.Error(), "the downloaded archive cannot be put in place: ") || gets != 1 {
		t.Fatalf("Load = %+v, refresh %+v, %d GET", a, a.Refresh, gets)
	}
	if last, known := readState(filepath.Join(s.Dir, "state.json")); !known || !last.Equal(stale) {
		t.Errorf("state = %v, %v; want %v, as it was", last, known, stale)
	}
	noTemporaryFiles(t, s)
}

// TestAGetWithNoCRC32CIsAccepted: a GET answer that gives no CRC-32C is read and kept
// (6.4, The archive).
func TestAGetWithNoCRC32CIsAccepted(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good}
	s := serve(t, o)
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || len(a.records) != 1 || a.Refresh != nil {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestTheServerHasTheSameBrokenFile (P19): the HEAD says the server's file equals the archive that
// fails the reading; the refresh succeeds, writes the state, and the State stays FailsReading.
func TestTheServerHasTheSameBrokenFile(t *testing.T) {
	damaged := zipBytes(t, floortest.Member{Name: "MAL-2026-0001.json", Data: []byte(madeUp), Damaged: true})
	o := &origin{body: damaged, headHash: googHash(damaged)}
	s := serve(t, o)
	put(t, s, damaged, clock.Add(-time.Hour))
	a := NewLoader(s).Load(context.Background())
	if heads, gets := o.counts(); a.State != FailsReading || a.Refresh != nil || heads != 1 || gets != 0 {
		t.Fatalf("Load = %+v, %d HEAD, %d GET", a, heads, gets)
	}
}

func TestLoadCannotOpenTheArchive(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a file with mode 000 can be opened by root, and Windows ignores the mode, so a file that cannot be opened cannot be made here")
	}
	good := zipBytes(t, reportA)
	o := &origin{get: func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) }}
	s := serve(t, o)
	put(t, s, good, clock)
	path := filepath.Join(s.Dir, "all.zip")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	if a := NewLoader(s).Load(context.Background()); a.State != CannotOpen || a.Err == nil || a.Path != path || a.Refresh == nil {
		t.Fatalf("Load = %+v", a)
	}
}

// TestStaleTemporaryFilesAreRemoved: at its start a refresh removes the temporary files of both
// kinds older than its time limit by the run's clock (K4), and keeps a younger one, which may be
// another run's live download (6.4, The archive).
func TestStaleTemporaryFilesAreRemoved(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, headHash: googHash(good)}
	s := serve(t, o)
	s.opts.totalTimeout = 5 * time.Minute
	put(t, s, good, clock.Add(-25*time.Hour))
	ages := map[string]time.Duration{
		"all.zip.tmp-old": 6 * time.Minute, "state.json.tmp-old": 6 * time.Minute,
		"all.zip.tmp-live": time.Minute, "keep.txt": time.Hour,
	}
	for name, age := range ages {
		path := filepath.Join(s.Dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, clock.Add(-age), clock.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	NewLoader(s).Load(context.Background())
	for name, kept := range map[string]bool{"all.zip.tmp-old": false, "state.json.tmp-old": false, "all.zip.tmp-live": true, "keep.txt": true} {
		if _, err := os.Stat(filepath.Join(s.Dir, name)); (err == nil) != kept {
			t.Errorf("%s: kept %v, want %v", name, err == nil, kept)
		}
	}
}

// TestAStateFileThatCannotBeWritten: the refresh's result stands, and StateErr says why
// (6.4, The reading).
func TestAStateFileThatCannotBeWritten(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, getHash: googHash(good)}
	s := serve(t, o)
	if err := os.MkdirAll(filepath.Join(s.Dir, "state.json", "inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || a.Refresh != nil || a.StateErr == nil {
		t.Fatalf("Load = %+v", a)
	}
}

// TestAStateTimeInTheFutureIsDue is Review Focus 3.
func TestAStateTimeInTheFutureIsDue(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, headHash: googHash(good)}
	s := serve(t, o)
	put(t, s, good, clock.Add(48*time.Hour))
	NewLoader(s).Load(context.Background())
	if heads, _ := o.counts(); heads != 1 {
		t.Errorf("%d HEAD; a refresh time in the future must count as absent", heads)
	}
	if last, _ := readState(filepath.Join(s.Dir, "state.json")); !last.Equal(clock) {
		t.Errorf("state = %v, want the run's clock", last)
	}
}

// unusedProxy is a proxy option for the address osv.invalid: a refresh that sends a request would
// name it, so a Failure whose Proxy is "" shows that no request was sent (block G of "Fixed texts").
func unusedProxy(t *testing.T) clientOptions {
	t.Helper()
	u, err := url.Parse("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	return clientOptions{proxy: http.ProxyURL(u)}
}

func TestNoCacheFolder(t *testing.T) {
	s := Source{
		DirErr: errors.New("$HOME is not defined"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t),
	}
	a := NewLoader(s).Load(context.Background())
	if a.State != Missing || a.Refresh == nil || a.Refresh.Cause.Error() != "the user's cache folder could not be found: $HOME is not defined" ||
		a.Refresh.Proxy != "" || a.Path != "" {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s = Source{
		Dir: filepath.Join(file, "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t),
	}
	if a := NewLoader(s).Load(context.Background()); a.State != Missing || a.Refresh == nil ||
		!strings.HasPrefix(a.Refresh.Cause.Error(), "the cache folder "+s.Dir+" cannot be made: ") || a.Refresh.Proxy != "" {
		t.Fatalf("a cache folder under a file: Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestACacheFolderThatIsNotAbsolute: Load refuses an empty or a relative Dir as the gap, with no
// request, no Path, and nothing read or made in the folder the run is in, where such a Dir would
// otherwise point. The working folder holds an archive and a fresh state file, which a Dir of ""
// would read.
func TestACacheFolderThatIsNotAbsolute(t *testing.T) {
	work := t.TempDir()
	t.Chdir(work)
	good := zipBytes(t, reportA)
	if err := os.WriteFile("all.zip", good, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeState(".", clock); err != nil {
		t.Fatal(err)
	}
	// "relative/osv" is relative on every system, and %q writes it with no escape.
	for _, dir := range []string{"", "relative/osv"} {
		o := &origin{body: good, headHash: googHash(good), getHash: googHash(good)}
		s := serve(t, o)
		s.Dir = dir
		a := NewLoader(s).Load(context.Background())
		want := `gofloor's cache folder "` + dir + `" is not an absolute path`
		if a.State != Missing || a.Refresh == nil || a.Refresh.Cause.Error() != want || a.Refresh.Proxy != "" || a.Path != "" {
			t.Errorf("Dir %q: Load = %+v, refresh %+v; want Missing caused by %q", dir, a, a.Refresh, want)
		}
		if heads, gets := o.counts(); heads+gets != 0 {
			t.Errorf("Dir %q: %d HEAD, %d GET; want none", dir, heads, gets)
		}
	}
	entries, err := os.ReadDir(work)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if strings.Join(names, " ") != "all.zip state.json" {
		t.Errorf("the working folder holds %q; want only all.zip and state.json", names)
	}
}

// TestACacheFolderThatCannotBeWritten: with no archive, a temporary file that cannot be created is
// the refresh's cause, and the State is Missing, the gap (5.1; Go's own error names a random file,
// tried on go1.26.0 and go1.27.3, so only the prefix is held). No request was sent.
func TestACacheFolderThatCannotBeWritten(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("root can write in a folder with mode 555, and Windows ignores the mode, so a folder that cannot be written cannot be made here")
	}
	s := Source{
		Dir: filepath.Join(t.TempDir(), "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t),
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(s.Dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(s.Dir, 0o755) })
	if a := NewLoader(s).Load(context.Background()); a.State != Missing || a.Refresh == nil ||
		!strings.HasPrefix(a.Refresh.Cause.Error(), "the cache folder "+s.Dir+" cannot be written: ") || a.Refresh.Proxy != "" {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}

func TestLoadLoadsOnce(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, getHash: googHash(good)}
	l := NewLoader(serve(t, o))
	if first, second := l.Load(context.Background()), l.Load(context.Background()); first != second {
		t.Error("the second Load gave another Archive")
	}
	if _, gets := o.counts(); gets != 1 {
		t.Errorf("%d GET, want 1", gets)
	}
}

// TestTheFailureNamesTheProxy: the proxy of the failed request, as scheme, host and port with no
// user information (P17); none for a loopback address from the environment.
func TestTheFailureNamesTheProxy(t *testing.T) {
	refused, err := url.Parse(floortest.RefusingAddress(t))
	if err != nil {
		t.Fatal(err)
	}
	proxy := &url.URL{Scheme: "http", User: url.UserPassword("user", "secret"), Host: refused.Host}
	s := Source{
		Dir: filepath.Join(t.TempDir(), "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: clientOptions{proxy: http.ProxyURL(proxy)},
	}
	if a := NewLoader(s).Load(context.Background()); a.Refresh == nil || a.Refresh.Proxy != "http://"+refused.Host {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
	s = Source{
		Dir: filepath.Join(t.TempDir(), "osv"), Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test",
		Now: func() time.Time { return clock },
	}
	if a := NewLoader(s).Load(context.Background()); a.Refresh == nil || a.Refresh.Proxy != "" {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestTheHarnessCacheFolderIsRead: the state file floortest writes is the one Load reads, so a run
// on it makes no request (9.3).
func TestTheHarnessCacheFolderIsRead(t *testing.T) {
	dir := floortest.CacheFolder(t, []floortest.Member{reportA}, clock)
	s := Source{
		Dir: filepath.Join(dir, "osv"), Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test",
		Now: func() time.Time { return clock },
	}
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || len(a.records) != 1 || a.Refresh != nil {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestATimeLimitThatEndsDuringTheHead: a time limit that ends before the HEAD's answer reads as the
// refresh's limit, not as Go's "context deadline exceeded" (X8).
// The HEAD handler waits at most 3 s, as the row "too long" of TestAFailedRefreshKeepsTheArchive
// does, so that only the 2 s time limit ends it.
func TestATimeLimitThatEndsDuringTheHead(t *testing.T) {
	good := zipBytes(t, reportA)
	var heads, gets int
	var mu sync.Mutex
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if r.Method == http.MethodHead {
			heads++
		} else {
			gets++
		}
		mu.Unlock()
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	s := Source{
		Dir: filepath.Join(t.TempDir(), "osv"), Address: ts.URL + "/Go/all.zip", UserAgent: "gofloor/test",
		Now:  func() time.Time { return clock },
		opts: clientOptions{headerTimeout: 5 * time.Second, idleTimeout: 5 * time.Second, totalTimeout: 2 * time.Second, roots: roots},
	}
	stale := clock.Add(-25 * time.Hour)
	put(t, s, good, stale)
	a := NewLoader(s).Load(context.Background())
	mu.Lock()
	defer mu.Unlock()
	if a.State != Ready || a.Refresh == nil || a.Refresh.Cause.Error() != "the refresh took longer than 2s" || heads != 1 || gets != 0 {
		t.Fatalf("Load = %+v, refresh %+v, %d HEAD, %d GET", a, a.Refresh, heads, gets)
	}
	if !a.Refresh.LastSuccess.Equal(stale) {
		t.Errorf("LastSuccess %v, want %v", a.Refresh.LastSuccess, stale)
	}
	noTemporaryFiles(t, s)
}

// TestMissingAlwaysHasARefresh: missing gives an Archive with no failed refresh one caused by the
// read's error, with no proxy, and keeps a failed refresh as it is. Load reaches the first case
// only when another process removes the archive between its Lstat and its read, so missing is
// called directly.
func TestMissingAlwaysHasARefresh(t *testing.T) {
	readErr := &fs.PathError{Op: "open", Path: "all.zip", Err: fs.ErrNotExist}
	a := &Archive{}
	missing(a, readErr, clock)
	if a.State != Missing || a.Refresh == nil || !errors.Is(a.Refresh.Cause, fs.ErrNotExist) || a.Refresh.Proxy != "" ||
		!a.Refresh.LastSuccess.Equal(clock) {
		t.Fatalf("with no refresh: Archive %+v, refresh %+v", a, a.Refresh)
	}
	failed := &Failure{Cause: errors.New("GET answered 500"), Proxy: "http://127.0.0.1:1"}
	a = &Archive{Refresh: failed}
	missing(a, readErr, clock)
	if a.State != Missing || a.Refresh != failed || a.Refresh.Cause.Error() != "GET answered 500" || a.Refresh.Proxy != "http://127.0.0.1:1" ||
		!a.Refresh.LastSuccess.IsZero() {
		t.Fatalf("with a failed refresh: Archive %+v, refresh %+v", a, a.Refresh)
	}
}

// TestADanglingLinkIsReplaced: a symbolic link at all.zip to a file that does not exist is an
// archive that exists and cannot be opened, so even with a fresh state the reading starts the one
// refresh it may make (14, point 8), whose download is renamed over the link.
func TestADanglingLinkIsReplaced(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, getHash: googHash(good)}
	s := serve(t, o)
	put(t, s, nil, clock.Add(-time.Hour))
	path := filepath.Join(s.Dir, "all.zip")
	if err := os.Symlink(filepath.Join(s.Dir, "absent.zip"), path); err != nil {
		t.Skipf("this system refuses a symbolic link here, so a dangling link cannot be made: %v", err)
	}
	a := NewLoader(s).Load(context.Background())
	if heads, gets := o.counts(); a.State != Ready || len(a.records) != 1 || a.Refresh != nil || heads != 0 || gets != 1 {
		t.Fatalf("Load = %+v, refresh %+v, %d HEAD, %d GET", a, a.Refresh, heads, gets)
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Errorf("all.zip after the refresh: %v, %v; want a regular file", info, err)
	}
	noTemporaryFiles(t, s)
}
