# Tasks 5 and 6: the state file, `x-goog-hash`, the client; the refresh and `Load`

Read `README.md` first. Spec: 6.4 "The archive" (lines 692 to 713), "The requests" (lines 714 to
730), "The reading" (lines 731 to 752); section 12, network use 3 and what the requests reveal
(lines 1617 to 1643); section 14, points 8 and 13; section 16, lines 2142 to 2183, 2234 to 2254.
Trials: `verify-round5-http.md` ("Consequences for the design", point 2) and
`verify-round5-concurrency.md` ("What the prototype does", "Consequences for the design"), whose
programs are evidence, not code to copy. Rulings B1, B2, B6 to B10 of the brief.

### Task 5: The state file, the daily limit, `x-goog-hash`, and the HTTP client

**Files:**
- Create: `internal/osv/state.go`, `internal/osv/goog.go`, `internal/osv/client.go`
- Test: `internal/osv/state_test.go`, `internal/osv/goog_test.go`, `internal/osv/client_test.go`

**Interfaces:**
- Consumes: nothing of earlier tasks.
- Produces: `func readState(path string) (last time.Time, known bool)`
  The time of the last successful refresh that the state file at path records
  (K3). known is false when the file is absent or cannot be read, which counts
  as no state file (6.4, line 739).
- Produces: `func writeState(dir string, last time.Time) error`
  Records last, in UTC to the second, as the last successful refresh in
  dir/state.json, so that a reader sees the old file or the new one and never
  a torn one (14, point 13); on an error the old file stays and nothing else
  is left in dir.
- Produces: `func due(archive bool, last time.Time, known bool, now time.Time) bool`
  Whether a run must refresh (B2): true unless the archive exists and its
  last known successful refresh lies within the 24 hours up to now.
- Produces: `func crc32cOf(h http.Header) (sum uint32, found bool, err error)`
  The CRC-32C that an answer's x-goog-hash fields give, from every part named
  exactly crc32c (6.4, lines 720 to 723). found false and err nil: none is
  given; err set: one cannot be used, or two disagree.
- Produces: `type clientOptions struct { headerTimeout, idleTimeout, totalTimeout time.Duration; maxBody int64; roots *x509.CertPool; proxy func(*http.Request) (*url.URL, error) }`
  Settings only tests give (A5, K5): the limits for an answer's headers, for a
  body that sends nothing, for a whole refresh, and of a body's size; the
  roots that a server's certificate must chain to; the proxy. A zero field
  means its default, as withDefaults gives it.
- Produces: `func (o clientOptions) withDefaults() clientOptions`
  o with each zero field replaced by its default (B1, K1): 30 s for headers,
  30 s for a body that sends nothing, 5 minutes for a refresh, 256 MiB for a
  body, the host's roots (nil) and http.ProxyFromEnvironment.
- Produces: `type client struct`
  gofloor's HTTP client for the archive: no redirect followed, no compression
  asked for, its User-Agent on every request and on a proxy's CONNECT.
- Produces: `func newClient(userAgent string, o clientOptions) *client`
  A client with o's settings after withDefaults. Like Go's default client, it
  keeps Go's dial and TLS handshake limits and speaks HTTP/2
  (verify-round5-http.md, consequence 2).
- Produces: `func (c *client) head(ctx context.Context, address string) (http.Header, error)`
  Sends HEAD and returns the answer's header. Errors: the request failed (Go's
  error), or the status is not 200: "HEAD <address> answered <status>".
- Produces: `func (c *client) get(ctx context.Context, address string, w io.Writer) (http.Header, error)`
  Sends GET, copies the body to w and returns the answer's header. Errors: as
  head; the body could not be taken whole and as sent ("Fixed texts", the
  refusals of the client); or ctx's cause when it ends.
- Produces: `func (c *client) proxyFor(address string) string`
  The proxy a request to address goes through, as its scheme, host and port,
  with no user information (P17); "" when it goes direct.

- [ ] **Step 1: Write the failing tests**

`internal/osv/state_test.go`:

```go
package osv

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var clock = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

func TestReadState(t *testing.T) {
	tests := []struct {
		name, content string
		want          time.Time
		known         bool
	}{
		{"a time in UTC", `{"last_success": "2026-11-20T12:00:00Z"}`, clock, true},
		{"a time with an offset", `{"last_success": "2026-11-20T07:00:00-05:00"}`, clock, true},
		{"cut short", `{"last_success": "2026-11`, time.Time{}, false},
		{"empty", ``, time.Time{}, false},
		{"no key", `{}`, time.Time{}, false},
		{"null", `{"last_success": null}`, time.Time{}, false},
		{"a number", `{"last_success": 5}`, time.Time{}, false},
		{"not RFC 3339", `{"last_success": "yesterday"}`, time.Time{}, false},
		{"an unknown key (K3)", `{"last_success": "2026-11-20T12:00:00Z", "sha256": "ab"}`, time.Time{}, false},
		{"text after it", `{"last_success": "2026-11-20T12:00:00Z"} {}`, time.Time{}, false},
	}
	for _, tt := range tests {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, known := readState(path); known != tt.known || !got.Equal(tt.want) {
			t.Errorf("%s: readState = %v, %v; want %v, %v", tt.name, got, known, tt.want, tt.known)
		}
	}
	if _, known := readState(filepath.Join(t.TempDir(), "state.json")); known {
		t.Error("a missing state file was read")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "state.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, known := readState(filepath.Join(dir, "state.json")); known {
		t.Error("a folder at the state file's path was read")
	}
}

// TestWriteState: the file names the time in UTC to the second, and no temporary file is left,
// also when the rename fails because a folder stands at the path.
func TestWriteState(t *testing.T) {
	dir := t.TempDir()
	if err := writeState(dir, clock.Add(500*time.Millisecond).In(time.FixedZone("x", 3600))); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err != nil || string(b) != "{\"last_success\": \"2026-11-20T12:00:00Z\"}\n" {
		t.Errorf("state.json = %q, %v", b, err)
	}
	blocked := t.TempDir()
	if err := os.MkdirAll(filepath.Join(blocked, "state.json", "inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeState(blocked, clock); err == nil {
		t.Error("writeState over a folder returned no error")
	}
	for _, d := range []string{dir, blocked} {
		if left, _ := filepath.Glob(filepath.Join(d, "state.json.tmp-*")); len(left) != 0 {
			t.Errorf("temporary files left: %q", left)
		}
	}
}

func TestDue(t *testing.T) {
	tests := []struct {
		name    string
		archive bool
		last    time.Time
		known   bool
		want    bool
	}{
		{"no archive", false, clock, true, true},
		{"no state", true, time.Time{}, false, true},
		{"refreshed just now", true, clock, true, false},
		{"23 h 59 min ago", true, clock.Add(-23*time.Hour - 59*time.Minute), true, false},
		{"24 h ago", true, clock.Add(-24 * time.Hour), true, true},
		{"in the future (Review Focus 3)", true, clock.Add(time.Minute), true, true},
	}
	for _, tt := range tests {
		if got := due(tt.archive, tt.last, tt.known, clock); got != tt.want {
			t.Errorf("%s: due = %v, want %v", tt.name, got, tt.want)
		}
	}
}
```

`internal/osv/goog_test.go` (values from the real server: `iskPoA==` is `8ac90fa0`,
verify-round5-http.md item 1; `bi7J2Q==` is `6e2ec9d9`, T4):

```go
package osv

import (
	"net/http"
	"testing"
)

func TestCRC32COf(t *testing.T) {
	const md5 = "md5=MfFOSP/yaezRHngoAOrqSA=="
	tests := []struct {
		name   string
		fields []string
		sum    uint32
		found  bool
		bad    bool
	}{
		{"no field", nil, 0, false, false},
		{"one field", []string{"crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"two fields, crc32c first", []string{"crc32c=bi7J2Q==", "md5=LZ/HZT418qBEEz3u8Mxh8Q=="}, 0x6e2ec9d9, true, false},
		{"two fields, md5 first", []string{md5, "crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"one field, two parts", []string{"crc32c=iskPoA==," + md5}, 0x8ac90fa0, true, false},
		{"one field, two parts and a space", []string{"crc32c=iskPoA==, " + md5}, 0x8ac90fa0, true, false},
		{"the name in capitals is another part", []string{"CRC32C=iskPoA=="}, 0, false, false},
		{"two that agree", []string{"crc32c=iskPoA==", "crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"md5 only", []string{md5}, 0, false, false},
		{"not base64", []string{"crc32c=!!notbase64!!"}, 0, false, true},
		{"three bytes", []string{"crc32c=AAAA"}, 0, false, true},
		{"empty", []string{"crc32c="}, 0, false, true},
		{"no padding", []string{"crc32c=iskPoA"}, 0, false, true},
		{"two that disagree", []string{"crc32c=iskPoA==", "crc32c=bi7J2Q=="}, 0, false, true},
	}
	for _, tt := range tests {
		h := http.Header{}
		for _, f := range tt.fields {
			h.Add("x-goog-hash", f)
		}
		sum, found, err := crc32cOf(h)
		if sum != tt.sum || found != tt.found || (err != nil) != tt.bad {
			t.Errorf("%s: crc32cOf = %08x, %v, %v", tt.name, sum, found, err)
		}
	}
}
```

`internal/osv/client_test.go`:

```go
package osv

import (
	"context"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// tlsServer starts an HTTPS test server, HTTP/2 on, with h, and gives the archive's address on it
// and a client that trusts it, with limit as its header and idle limits and a body limit of 64
// bytes.
func tlsServer(t *testing.T, h http.HandlerFunc, limit time.Duration) (string, *client) {
	t.Helper()
	ts := httptest.NewUnstartedServer(h)
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	return ts.URL + "/Go/all.zip", newClient("gofloor/test", clientOptions{
		headerTimeout: limit, idleTimeout: limit, maxBody: 64, roots: roots})
}

// TestTheDefaultLimits: the zero options give the limits the spec proposes (6.4, lines 723 to 727;
// K1) and the environment's proxy; a field that is set is kept.
func TestTheDefaultLimits(t *testing.T) {
	o := clientOptions{}.withDefaults()
	if o.headerTimeout != 30*time.Second || o.idleTimeout != 30*time.Second || o.totalTimeout != 5*time.Minute ||
		o.maxBody != 256<<20 || o.roots != nil || reflect.ValueOf(o.proxy).Pointer() != reflect.ValueOf(http.ProxyFromEnvironment).Pointer() {
		t.Errorf("clientOptions{}.withDefaults() = %+v", o)
	}
	if o := (clientOptions{headerTimeout: time.Second, maxBody: 64}).withDefaults(); o.headerTimeout != time.Second || o.maxBody != 64 || o.idleTimeout != 30*time.Second {
		t.Errorf("set fields: withDefaults() = %+v", o)
	}
}

// proxyChild names the variable that makes this test binary, run again, the child of
// TestTheClientTakesItsProxyFromTheEnvironment.
const proxyChild = "GOFLOOR_TEST_PROXY_CHILD"

// proxyVariables are the variables that ProxyFromEnvironment reads, in both cases.
var proxyVariables = []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "NO_PROXY", "no_proxy", "REQUEST_METHOD"}

// TestTheClientTakesItsProxyFromTheEnvironment: the zero options read HTTPS_PROXY, https_proxy and
// NO_PROXY (6.4, lines 717 to 719). Go reads them once per process (verify-round5-http.md, item 3),
// so each case runs this test binary again as a child, with this process's environment less every
// proxy variable, plus the case's; the child prints proxyFor and makes no request. The values that
// Go cannot parse are plan-2-review-trials.md, trial 8; the upper case winning is read in go1.27.3,
// src/vendor/golang.org/x/net/http/httpproxy/proxy.go:92-106.
func TestTheClientTakesItsProxyFromTheEnvironment(t *testing.T) {
	if os.Getenv(proxyChild) != "" {
		return
	}
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{"a user and a password", []string{"HTTPS_PROXY=http://user:secret@127.0.0.1:1"}, "http://127.0.0.1:1"},
		{"a value Go ignores", []string{"HTTPS_PROXY=%zz"}, ""},
		{"a value Go reads as a proxy named http", []string{"HTTPS_PROXY=http://[::1"}, "http://http:"},
		{"NO_PROXY names the host", []string{"HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=osv.invalid"}, ""},
		{"https_proxy alone", []string{"https_proxy=http://127.0.0.1:2"}, "http://127.0.0.1:2"},
		{"both cases, the upper one wins", []string{"HTTPS_PROXY=http://127.0.0.1:1", "https_proxy=http://127.0.0.1:2"}, "http://127.0.0.1:1"},
	}
	for _, tt := range tests {
		if runtime.GOOS == "windows" && strings.HasPrefix(tt.name, "both cases") {
			t.Logf("%s: not run, since Windows does not tell the two cases of a variable's name apart", tt.name)
			continue
		}
		env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
			name, _, _ := strings.Cut(kv, "=")
			return slices.ContainsFunc(proxyVariables, func(p string) bool {
				return p == name || runtime.GOOS == "windows" && strings.EqualFold(p, name)
			})
		})
		cmd := exec.Command(os.Args[0], "-test.run=^TestTheProxyOfTheEnvironmentChild$", "-test.count=1")
		cmd.Env = append(append(env, proxyChild+"=1"), tt.env...)
		out, err := cmd.Output()
		got, found := "", false
		for _, line := range strings.Split(string(out), "\n") {
			if v, ok := strings.CutPrefix(line, "proxyFor="); ok {
				got, found = v, true
			}
		}
		if err != nil || !found || got != fmt.Sprintf("%q", tt.want) {
			t.Errorf("%s: the child printed %q, %v; want proxyFor=%q", tt.name, out, err, tt.want)
		}
	}
}

// TestTheProxyOfTheEnvironmentChild prints proxyFor of a zero-option client, and only in the child
// that TestTheClientTakesItsProxyFromTheEnvironment starts.
func TestTheProxyOfTheEnvironmentChild(t *testing.T) {
	if os.Getenv(proxyChild) == "" {
		return
	}
	fmt.Printf("proxyFor=%q\n", newClient("gofloor/test", clientOptions{}).proxyFor("https://osv.invalid/Go/all.zip"))
}

// TestTheClientSendsItsUserAgentAndNoAcceptEncoding: Go's default asks for gzip on a GET, which
// changes the bytes when a server compresses (verify-round5-http.md, item 2).
func TestTheClientSendsItsUserAgentAndNoAcceptEncoding(t *testing.T) {
	var mu sync.Mutex
	var seen []http.Header
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Clone())
		mu.Unlock()
	}))
	defer ts.Close()
	c := newClient("gofloor/test", clientOptions{})
	if _, err := c.head(context.Background(), ts.URL+"/Go/all.zip"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.get(context.Background(), ts.URL+"/Go/all.zip", io.Discard); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, h := range seen {
		if h.Get("User-Agent") != "gofloor/test" || h.Get("Accept-Encoding") != "" {
			t.Errorf("request headers %v", h)
		}
	}
	if len(seen) != 2 {
		t.Errorf("%d requests, want 2", len(seen))
	}
}

// TestTheProxySeesTheUserAgent: the CONNECT request carries gofloor's User-Agent, which only the
// transport's ProxyConnectHeader sets (verify-round5-http.md, 2c); a proxy's refusal fails the
// request with no direct attempt. Go's http.Server hands the CONNECT to the handler
// (plan-2-review-trials.md, trial 2, both toolchains).
func TestTheProxySeesTheUserAgent(t *testing.T) {
	var mu sync.Mutex
	var agent string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if r.Method == http.MethodConnect {
			agent = r.Header.Get("User-Agent")
		}
		mu.Unlock()
		http.Error(w, "no", http.StatusForbidden)
	}))
	defer proxy.Close()
	u, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	c := newClient("gofloor/test", clientOptions{proxy: http.ProxyURL(u)})
	const address = "https://osv.invalid/Go/all.zip"
	if _, err := c.head(context.Background(), address); err == nil || !strings.Contains(err.Error(), "Forbidden") {
		t.Fatalf("head through a refusing proxy: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if agent != "gofloor/test" || c.proxyFor(address) != proxy.URL {
		t.Errorf("CONNECT User-Agent %q, proxyFor %q", agent, c.proxyFor(address))
	}
}

func TestProxyFor(t *testing.T) {
	u, err := url.Parse("http://user:secret@127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	if got := newClient("gofloor/test", clientOptions{proxy: http.ProxyURL(u)}).proxyFor("https://osv.invalid/Go/all.zip"); got != "http://127.0.0.1:1" {
		t.Errorf("proxyFor = %q", got)
	}
	// Loopback never goes through a proxy from the environment (verify-round5-http.md, item 3).
	if got := newClient("gofloor/test", clientOptions{}).proxyFor("https://127.0.0.1:1/Go/all.zip"); got != "" {
		t.Errorf("proxyFor of a loopback address = %q", got)
	}
}

// wait blocks a handler until its request ends, or for 5 s, so that a client that lacks its limit
// fails the test instead of hanging it.
func wait(r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-time.After(5 * time.Second):
	}
}

// TestTheClientRefuses: each answer that 6.4 and B9 refuse is an error, with the text named. The
// cases that wait for a limit have 200 ms; the others have 5 s, so that a slow machine cannot turn
// their answer into a timeout. The tests run over HTTP/2, and a body cut short is unexpected EOF
// there too (plan-2-review-trials.md, trial 3, both toolchains).
func TestTheClientRefuses(t *testing.T) {
	const short, long = 200 * time.Millisecond, 5 * time.Second
	tests := []struct {
		name  string
		head  bool
		limit time.Duration
		h     http.HandlerFunc
		want  string // a part of the error's text; "" for any error
	}{
		{"HEAD 404", true, long, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, "answered 404 Not Found"},
		{"GET 500", false, long, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) }, "answered 500 Internal Server Error"},
		{"a redirect", false, long, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://127.0.0.1:1/Go/all.zip", http.StatusFound)
		}, "answered 302 Found"},
		{"gzip", false, long, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = w.Write([]byte("x"))
		}, "answered with Content-Encoding gzip"},
		{"over the limit", false, long, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(make([]byte, 65)) }, "is larger than 64 bytes"},
		{"cut short", false, long, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write(make([]byte, 50))
		}, ""},
		{"headers that never come", true, short, func(w http.ResponseWriter, r *http.Request) { wait(r) }, ""},
		{"a body that stops", false, short, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "60")
			_, _ = w.Write(make([]byte, 10))
			w.(http.Flusher).Flush()
			wait(r)
		}, "no byte of the body came for 200ms"},
	}
	for _, tt := range tests {
		address, c := tlsServer(t, tt.h, tt.limit)
		start := time.Now()
		var err error
		if tt.head {
			_, err = c.head(context.Background(), address)
		} else {
			_, err = c.get(context.Background(), address, io.Discard)
		}
		if err == nil || !strings.Contains(err.Error(), tt.want) || time.Since(start) > 5*time.Second {
			t.Errorf("%s: err %v after %v", tt.name, err, time.Since(start))
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/osv/ -run 'TestReadState|TestWriteState|TestDue|TestCRC32COf|TestTheDefaultLimits|TestTheClient|TestTheProxy|TestProxyFor'`
Expected: FAIL, `undefined: readState`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`readState`: a `json.Decoder` with `DisallowUnknownFields` into `struct{ LastSuccess *string
\`json:"last_success"\` }`, then a second `Decode` must give `io.EOF`; the string must parse with
`time.RFC3339`. `writeState` writes `{"last_success": "<last.UTC() in RFC 3339>"}` and a newline.

`crc32cOf`: `h.Values("x-goog-hash")`, each split on `,`, each part trimmed and cut at its first
`=`; a part whose name is exactly `crc32c`, as 6.4 writes it (a part named `CRC32C` is another
part, and ignored), decodes with `base64.StdEncoding` to exactly 4 bytes, read big-endian
(section 16, line 2147: "its 4 bytes big-endian in standard base64"). Errors name the part:
`x-goog-hash part "crc32c=AAAA" is not 4 bytes of standard base64`;
`x-goog-hash holds two different crc32c values`.

`withDefaults`: each zero field takes its default from the Interfaces block; a field that is set
is kept.

`newClient`: `o = o.withDefaults()`; `http.DefaultTransport.(*http.Transport).Clone()`; `Proxy` is
`o.proxy`; `ResponseHeaderTimeout` the header limit; `DisableCompression: true`;
`ProxyConnectHeader` holds `User-Agent: <userAgent>`; with `o.roots`, `TLSClientConfig` is
`&tls.Config{RootCAs: o.roots}` (the clone keeps `ForceAttemptHTTP2`). The `http.Client` has
`CheckRedirect` returning `http.ErrUseLastResponse`, so a 3xx comes back as an answer and fails the
status check. Each request sets `User-Agent`. `get`: refuse each `Content-Encoding` value that is
not `identity` (any case); copy through a reader that resets a timer on each read that returns
bytes and, when the timer fires, cancels the request's context with the cause
`no byte of the body came for <idle limit>` (`context.WithCancelCause`); copy at most the size
limit plus one byte, and more is `the body of GET <address> is larger than <limit> bytes`; when the
context has a cause (`context.Cause`), return it in place of the read's error, since over HTTP/2
the read says only `context canceled` (verify-round5-http.md, item 4). `proxyFor`: call the
transport's `Proxy` on a `GET` request for the address; a URL `u` gives
`(&url.URL{Scheme: u.Scheme, Host: u.Host}).String()`, which keeps the port and drops any user
name or password (`http://user:secret@127.0.0.1:1` gives `http://127.0.0.1:1`, and
`http://http://[::1`, as Go reads a value it cannot parse, gives `http://http:`: tried by the
reviser of this plan on go1.26.0 and go1.27.3, no report kept); nil or an error gives `""`.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Add the state file, the x-goog-hash reading and an HTTP client with the limits of 6.4`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A state file that is absent or cannot be read | define-out | readState gives no known time, and due treats that as no state file (6.4, line 739) | `TestReadState`, `TestDue` |
| A state file that cannot be written | expose | writeState returns the error and leaves the old file and no temporary one, so that a caller can report it apart from what it wrote it for | `TestWriteState` |
| An x-goog-hash crc32c that cannot be used | expose | crc32cOf tells "none given" from "given and unusable", so that a caller can treat the two apart | `TestCRC32COf` |
| A request that fails, a status other than 200, a Content-Encoding, a body over the limit, cut short or silent | aggregate | one error of head or get, with its text | `TestTheClientRefuses` |
| The limits and the proxy (clientOptions) | default | withDefaults gives the spec's proposed values and the environment's proxy for every zero field | `TestTheDefaultLimits`, `TestTheClientTakesItsProxyFromTheEnvironment` |

Handlers callers must write: 2 (a state file not written; a CRC-32C that cannot be used)
```

```
git add internal/osv/state.go internal/osv/goog.go internal/osv/client.go internal/osv/state_test.go internal/osv/goog_test.go internal/osv/client_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 6: The refresh and the one load of a run

**Files:**
- Create: `internal/osv/refresh.go`, `internal/osv/load.go`
- Modify: `internal/floortest/archive.go`
- Test: `internal/osv/load_test.go`, `internal/floortest/floortest_test.go`

**Interfaces:**
- Consumes: Task 3's `readArchive`, `readArchiveFile`, `record`, `floortest.Member`,
  `floortest.WriteArchive`; Task 4's `Archive`, `State` and its values, `Failure`; Task 5's
  `readState`, `writeState`, `due`, `crc32cOf`, `clientOptions`, `clientOptions.withDefaults`,
  `newClient`, `client.head`, `client.get`, `client.proxyFor`; Task 3's test helper
  `writeArchive` and constant `madeUp` (`zip_test.go`); Task 5's test variable `clock`
  (`state_test.go`).
- Produces: `type Source struct { Dir string; DirErr error; Address, UserAgent string; Now func() time.Time }`
  Where one run's archive comes from and is kept: Dir holds all.zip and
  state.json, and is empty when DirErr says why the user's cache folder could
  not be found; Address is the archive's URL; UserAgent goes on every request;
  Now is the run's clock, nil for time.Now. Tests in osv also set its options.
- Produces: `type Loader struct`
  One run's access to the archive, shared by its modules (A3).
- Produces: `func NewLoader(s Source) *Loader`
  A Loader for s, which has made no request and read nothing yet.
- Produces: `func (l *Loader) Load(ctx context.Context) *Archive`
  Refreshes the archive when due and reads it, refreshing once more when the
  reading fails and no refresh was made (B8); the first call does the work and
  every later call returns the same Archive. Never fails: the Archive's State,
  Err, Refresh and StateErr say what happened.
- Produces: `func refresh(ctx context.Context, s Source, c *client, now time.Time) (recs []record, replaced bool, stateErr error, fail *Failure)`
  One refresh by the steps of B9. replaced: a download was read and renamed
  over the archive, and recs are its records; false with fail nil: the
  server's file equals the archive on disk. fail: the refresh failed and the
  archive is as it was; its Proxy is set only when a request was sent, and
  Load sets LastSuccess. stateErr: it succeeded and its time was not written.
- Produces: `func CacheFolder(t testing.TB, members []Member, last time.Time) string`
  (in `internal/floortest`) A new temporary folder laid out as gofloor's cache
  folder: osv/all.zip of members (none for nil) and osv/state.json naming last
  as the last successful refresh (none for the zero time). Returns the folder
  the command joins "osv" to.
- Produces: `func RefusingAddress(t testing.TB) string`
  (in `internal/floortest`) An https address on 127.0.0.1 at a port where a
  listener was just opened and closed, so that a request there is refused at
  once (B6, K11).

- [ ] **Step 1: Write the failing tests**

`internal/floortest/floortest_test.go`, add:

```go
func TestCacheFolder(t *testing.T) {
	last := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	dir := CacheFolder(t, []Member{{Name: "a.json", Data: []byte("{}")}}, last)
	if _, err := os.Stat(filepath.Join(dir, "osv", "all.zip")); err != nil {
		t.Error(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "osv", "state.json")); err != nil || string(b) != "{\"last_success\": \"2026-11-20T12:00:00Z\"}\n" {
		t.Errorf("state.json = %q, %v", b, err)
	}
	empty := CacheFolder(t, nil, time.Time{})
	for _, name := range []string{"all.zip", "state.json"} {
		if _, err := os.Stat(filepath.Join(empty, "osv", name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRefusingAddress(t *testing.T) {
	address := RefusingAddress(t)
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Hostname() != "127.0.0.1" || u.Path != "/Go/all.zip" {
		t.Fatalf("RefusingAddress = %q, %v", address, err)
	}
	if c, err := net.DialTimeout("tcp", u.Host, 5*time.Second); err == nil {
		c.Close()
		t.Errorf("a connection to %s was accepted", u.Host)
	}
}
```

`internal/osv/load_test.go`:

```go
package osv

import (
	"archive/zip"
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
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
	return Source{Dir: filepath.Join(t.TempDir(), "osv"), Address: ts.URL + "/Go/all.zip", UserAgent: "gofloor/test",
		Now:  func() time.Time { return clock },
		opts: clientOptions{headerTimeout: 5 * time.Second, idleTimeout: 5 * time.Second, totalTimeout: 30 * time.Second, roots: roots}}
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
// with one gofloor cannot use, which counts as none (6.4, lines 721 to 722).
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

// TestAFailedRefreshKeepsTheArchive: each failure of B9 leaves the archive and the state file as
// they were, removes the temporary file, and is the Archive's Refresh; with no archive the State is
// Missing, the gap.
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
				w.(http.Flusher).Flush()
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
// archive that fails the reading (B8; 14, point 8); a refresh that fails then leaves FailsReading.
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
// makes no second refresh (14, point 8, line 1769: at most one refresh in a run).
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
// (6.4, lines 700 to 702); here a folder that holds a file stands at all.zip, so the rename fails.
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

// TestAGetWithNoCRC32CIsAccepted: a GET answer that gives no CRC-32C is read and kept (6.4, lines
// 697 to 699).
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
// another run's live download (verify-round5-concurrency.md, "Proposed cleanup rule, tried").
func TestStaleTemporaryFilesAreRemoved(t *testing.T) {
	good := zipBytes(t, reportA)
	o := &origin{body: good, headHash: googHash(good)}
	s := serve(t, o)
	s.opts.totalTimeout = 5 * time.Minute
	put(t, s, good, clock.Add(-25*time.Hour))
	ages := map[string]time.Duration{"all.zip.tmp-old": 6 * time.Minute, "state.json.tmp-old": 6 * time.Minute,
		"all.zip.tmp-live": time.Minute, "keep.txt": time.Hour}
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

// TestAStateFileThatCannotBeWritten: the refresh's result stands, and StateErr says why (B9).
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
// name it, so a Failure whose Proxy is "" shows that no request was sent (S11).
func unusedProxy(t *testing.T) clientOptions {
	u, err := url.Parse("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	return clientOptions{proxy: http.ProxyURL(u)}
}

func TestNoCacheFolder(t *testing.T) {
	s := Source{DirErr: errors.New("$HOME is not defined"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t)}
	a := NewLoader(s).Load(context.Background())
	if a.State != Missing || a.Refresh == nil || a.Refresh.Cause.Error() != "the user's cache folder could not be found: $HOME is not defined" ||
		a.Refresh.Proxy != "" {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s = Source{Dir: filepath.Join(file, "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t)}
	if a := NewLoader(s).Load(context.Background()); a.State != Missing || a.Refresh == nil ||
		!strings.HasPrefix(a.Refresh.Cause.Error(), "the cache folder "+s.Dir+" cannot be made: ") || a.Refresh.Proxy != "" {
		t.Fatalf("a cache folder under a file: Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestACacheFolderThatCannotBeWritten: with no archive, a temporary file that cannot be created is
// the refresh's cause, and the State is Missing, the gap (B7: "found, made or written";
// plan-2-review-trials.md, trial 5, gives Go's own error a random name, so only the prefix is
// held). No request was sent.
func TestACacheFolderThatCannotBeWritten(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("root can write in a folder with mode 555, and Windows ignores the mode, so a folder that cannot be written cannot be made here")
	}
	s := Source{Dir: filepath.Join(t.TempDir(), "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: unusedProxy(t)}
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
	s := Source{Dir: filepath.Join(t.TempDir(), "osv"), Address: "https://osv.invalid/Go/all.zip", UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }, opts: clientOptions{proxy: http.ProxyURL(proxy)}}
	if a := NewLoader(s).Load(context.Background()); a.Refresh == nil || a.Refresh.Proxy != "http://"+refused.Host {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
	s = Source{Dir: filepath.Join(t.TempDir(), "osv"), Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }}
	if a := NewLoader(s).Load(context.Background()); a.Refresh == nil || a.Refresh.Proxy != "" {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}

// TestTheHarnessCacheFolderIsRead: the state file floortest writes is the one Load reads, so a run
// on it makes no request (D4).
func TestTheHarnessCacheFolderIsRead(t *testing.T) {
	dir := floortest.CacheFolder(t, []floortest.Member{reportA}, clock)
	s := Source{Dir: filepath.Join(dir, "osv"), Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test",
		Now: func() time.Time { return clock }}
	if a := NewLoader(s).Load(context.Background()); a.State != Ready || len(a.records) != 1 || a.Refresh != nil {
		t.Fatalf("Load = %+v, refresh %+v", a, a.Refresh)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/osv/ ./internal/floortest/`
Expected: FAIL, `undefined: NewLoader` and `undefined: CacheFolder`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`CacheFolder` writes `osv/all.zip` with `WriteArchive` and `osv/state.json` as
`{"last_success": "<last in UTC, RFC 3339>"}` and a newline (K3). `RefusingAddress` listens on
`127.0.0.1:0`, closes the listener, and returns `https://127.0.0.1:<port>/Go/all.zip`.

`Source` has one more, unexported field, `opts clientOptions`. `NewLoader` builds the client with
`newClient(s.UserAgent, s.opts)`; `Load` runs once under a `sync.Once` (no package state, A3).

`refresh`, by B9, with its time limit `s.opts.withDefaults().totalTimeout` (5 minutes when the
option is zero), under `context.WithTimeoutCause(ctx, <time limit>, <the refresh took longer than
<time limit>>)`:

1. `os.MkdirAll(s.Dir, 0o777)`; an error is `the cache folder <dir> cannot be made: <error>`.
2. Remove each file of `s.Dir` matching `all.zip.tmp-*` or `state.json.tmp-*` whose modification
   time is before `now` less the time limit (K4). An error here is ignored; it changes no result.
3. When `all.zip` can be read, compute its CRC-32C (Castagnoli table, `hash/crc32`) and send
   `HEAD`; a failed `HEAD` is the refresh's error. When the answer's CRC-32C is usable and equal,
   write the state file and return `replaced` false with the state file's error.
4. Otherwise `os.CreateTemp(s.Dir, "all.zip.tmp-*")`; an error is `the cache folder <dir> cannot
   be written: <error>` (B7). Then `GET` into the file and a CRC-32C hash at once. A CRC-32C in
   the answer that cannot be used is `the GET answer's x-goog-hash holds no CRC-32C gofloor can
   use: <error>`; one that differs is `the body's CRC-32C <8 hex digits> differs from the GET
   answer's <8 hex digits>` (verify-round5-http.md, 4e).
5. `readArchive` through the same open file and its size; an error is `the downloaded archive fails
   the reading: <error>`.
6. Close the file and rename it over `all.zip`; an error is `the downloaded archive cannot be put in
   place: <error>`. On Windows a rename over an archive another run holds open can fail (6.4,
   lines 706 to 708): the same error.
7. Write the state file; return the records, `replaced` true, and the state file's error.

Any error removes the temporary file, leaves `all.zip` and `state.json` as they were, and is
returned as `&Failure{Cause: <error>, Proxy: <proxy>}`. `<proxy>` is `c.proxyFor(s.Address)` when
step 3 or step 4 sent a request, and `""` when the refresh failed before its first request (step
1, or step 4's temporary file with no `HEAD` sent before it): a proxy that played no part is not
named (S11).

`Load`: `now` is `s.Now()`. With `s.DirErr` set: `Missing`, with `Refresh` caused by
`the user's cache folder could not be found: <DirErr>`, no proxy and no request. Otherwise `last,
known := readState(<Dir>/state.json)`; "the archive exists" means `os.Lstat(<Dir>/all.zip)`
succeeds; when `due(<the archive exists>, last, known, now)`, refresh: a replaced archive is
`Ready` with its records and `StateErr` set from the refresh; an unchanged one goes on to the reading with `StateErr` set from the
refresh; a failure becomes `Refresh`. Then `readArchiveFile(<Dir>/all.zip)`: success is `Ready`;
when the archive does not exist, `Missing` (this covers a cache folder that cannot be made, where
the open fails with `ENOTDIR`, which is not `fs.ErrNotExist`, read in go1.27.3
`syscall/syscall_unix.go:126-127`: B7); any other error, when no refresh was made yet in this run,
starts one refresh whatever the time (B8) with the same outcomes, and then the archive is read
again. What is left: `Ready`; `Missing`; `CannotOpen` when the archive exists and could not be
opened, `FailsReading` otherwise, each with `Err`. Load sets the `LastSuccess` of `Refresh` to
`last` when `known` is true and `last` is not later than `now`, and leaves it zero otherwise (a
time later than the run's clock counts as absent, 6.4, lines 739 to 740). `Address` and `Path` are
always set.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.
`TestLoadCannotOpenTheArchive` and `TestACacheFolderThatCannotBeWritten` report SKIP only on
Windows or as root.

- [ ] **Step 5: Commit**

Message file: `Refresh the OSV archive at most once a day into the cache folder and load it once per run`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A refresh that fails, for any cause | aggregate | one Failure with its cause, its proxy when a request was sent, and the last success; the archive on disk stays in use, or the State is Missing | `TestAFailedRefreshKeepsTheArchive`, `TestNoCacheFolder`, `TestACacheFolderThatCannotBeWritten`, `TestARenameThatFailsKeepsTheState`, `TestLoadRefreshesAtMostOnce` |
| An archive that fails the reading, with no refresh yet in this run | mask | one more refresh whatever the time (B8) | `TestLoadRefreshesOnceWhenTheArchiveFailsTheReading` |
| An archive that cannot be opened or fails the reading after that | expose | the State CannotOpen or FailsReading, with Err, lets a caller tell an archive it cannot use from a missing one | `TestLoadCannotOpenTheArchive`, `TestTheServerHasTheSameBrokenFile`, `TestLoadRefreshesAtMostOnce` |
| Temporary files that cannot be removed at the start of a refresh | mask | they change no result; a later refresh tries again | none observes it: a removal fails only in a folder that cannot be written, where step 4 then fails with its own cause (`TestACacheFolderThatCannotBeWritten`) |
| A state file that cannot be written | expose | StateErr beside a refresh that succeeded, so that a caller reports it and keeps the result (B9) | `TestAStateFileThatCannotBeWritten` |

Handlers callers must write: 2 (the switch on State; StateErr)
```

```
git add internal/osv/refresh.go internal/osv/load.go internal/osv/load_test.go internal/floortest/archive.go internal/floortest/floortest_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
