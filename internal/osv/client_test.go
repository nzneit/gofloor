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
		headerTimeout: limit, idleTimeout: limit, maxBody: 64, roots: roots,
	})
}

// TestTheDefaultLimits: the zero options give the limits the spec proposes (6.4, The requests;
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
// NO_PROXY (6.4, The requests). Go reads them once per process, so each case runs this test
// binary again as a child, with this process's environment less every proxy variable, plus the
// case's; the child prints proxyFor and makes no request. What Go does with the values that it
// cannot parse was tried on go1.26.0 and go1.27.3; the upper case winning is read in go1.27.3,
// src/vendor/golang.org/x/net/http/httpproxy/proxy.go:92-106.
func TestTheClientTakesItsProxyFromTheEnvironment(t *testing.T) {
	if os.Getenv(proxyChild) != "" {
		return
	}
	tests := []struct {
		name     string
		env      []string
		loopback bool // want is for the loopback address, not for osv.invalid
		want     string
	}{
		{"a user and a password", []string{"HTTPS_PROXY=http://user:secret@127.0.0.1:1"}, false, "http://127.0.0.1:1"},
		{"a value Go ignores", []string{"HTTPS_PROXY=%zz"}, false, ""},
		{"a value Go reads as a proxy named http", []string{"HTTPS_PROXY=http://[::1"}, false, "http://http:"},
		{"NO_PROXY names the host", []string{"HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=osv.invalid"}, false, ""},
		{"https_proxy alone", []string{"https_proxy=http://127.0.0.1:2"}, false, "http://127.0.0.1:2"},
		{"both cases, the upper one wins", []string{"HTTPS_PROXY=http://127.0.0.1:1", "https_proxy=http://127.0.0.1:2"}, false, "http://127.0.0.1:1"},
		// Loopback never goes through a proxy from the environment, which every "Proxy: none"
		// expected for a test's loopback address rests on.
		{"a loopback address with HTTPS_PROXY set", []string{"HTTPS_PROXY=http://127.0.0.1:1"}, true, ""},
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
		cmd := exec.CommandContext(context.Background(), os.Args[0], "-test.run=^TestTheProxyOfTheEnvironmentChild$", "-test.count=1")
		cmd.Env = append(append(env, proxyChild+"=1"), tt.env...)
		out, err := cmd.Output()
		prefix := "proxyFor="
		if tt.loopback {
			prefix = "loopback="
		}
		got, found := "", false
		for line := range strings.SplitSeq(string(out), "\n") {
			if v, ok := strings.CutPrefix(line, prefix); ok {
				got, found = v, true
			}
		}
		if err != nil || !found || got != fmt.Sprintf("%q", tt.want) {
			t.Errorf("%s: the child printed %q, %v; want %s%q", tt.name, out, err, prefix, tt.want)
		}
	}
}

// TestTheProxyOfTheEnvironmentChild prints proxyFor of a zero-option client, for osv.invalid and
// for a loopback address, and only in the child that TestTheClientTakesItsProxyFromTheEnvironment
// starts.
func TestTheProxyOfTheEnvironmentChild(t *testing.T) {
	if os.Getenv(proxyChild) == "" {
		return
	}
	c := newClient("gofloor/test", clientOptions{})
	fmt.Printf("proxyFor=%q\n", c.proxyFor("https://osv.invalid/Go/all.zip"))
	fmt.Printf("loopback=%q\n", c.proxyFor("https://127.0.0.1:1/Go/all.zip"))
}

// TestTheClientSendsItsUserAgentAndNoAcceptEncoding: Go's default asks for gzip on a GET, which
// changes the bytes when a server compresses.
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
// transport's ProxyConnectHeader sets; a proxy's refusal fails the request with no direct attempt.
// Go's http.Server hands the CONNECT to the handler (tried on go1.26.0 and go1.27.3).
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
	// Loopback never goes through a proxy from the environment;
	// TestTheClientTakesItsProxyFromTheEnvironment holds it with HTTPS_PROXY set.
	if got := newClient("gofloor/test", clientOptions{}).proxyFor("https://127.0.0.1:1/Go/all.zip"); got != "" {
		t.Errorf("proxyFor of a loopback address = %q", got)
	}
}

// TestTheStatusTextNamesTheMethodAndTheAddress: an answer other than 200 is refused with the
// whole text "<method> <address> answered <status>".
func TestTheStatusTextNamesTheMethodAndTheAddress(t *testing.T) {
	address, c := tlsServer(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, 5*time.Second)
	if _, err := c.head(context.Background(), address); err == nil || err.Error() != "HEAD "+address+" answered 404 Not Found" {
		t.Errorf("head: %v; want %q", err, "HEAD "+address+" answered 404 Not Found")
	}
	if _, err := c.get(context.Background(), address, io.Discard); err == nil || err.Error() != "GET "+address+" answered 404 Not Found" {
		t.Errorf("get: %v; want %q", err, "GET "+address+" answered 404 Not Found")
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

// TestTheClientRefuses: each answer that 6.4 refuses (The archive and The requests) is an error,
// with the text named. The cases that wait for a limit have 200 ms; the others have 5 s, so that a
// slow machine cannot turn their answer into a timeout. The tests run over HTTP/2, and a body cut
// short is unexpected EOF there too (tried on go1.26.0 and go1.27.3).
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
			flusher, ok := w.(http.Flusher)
			if !ok {
				t.Errorf("the test server's writer is not an http.Flusher")
				return
			}
			flusher.Flush()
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
