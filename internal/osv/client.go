package osv

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// clientOptions are settings only tests give (K5): the limits for an
// answer's headers, for a body that sends nothing, for a whole refresh, and of
// a body's size; the roots that a server's certificate must chain to; the
// proxy. A zero field means its default, as withDefaults gives it.
type clientOptions struct {
	headerTimeout, idleTimeout, totalTimeout time.Duration
	maxBody                                  int64
	roots                                    *x509.CertPool
	proxy                                    func(*http.Request) (*url.URL, error)
}

// withDefaults is o with each zero field replaced by its default (K1):
// 30 s for headers, 30 s for a body that sends nothing, 5 minutes for a
// refresh, 256 MiB for a body, the host's roots (nil) and
// http.ProxyFromEnvironment.
func (o clientOptions) withDefaults() clientOptions {
	if o.headerTimeout == 0 {
		o.headerTimeout = 30 * time.Second
	}
	if o.idleTimeout == 0 {
		o.idleTimeout = 30 * time.Second
	}
	if o.totalTimeout == 0 {
		o.totalTimeout = 5 * time.Minute
	}
	if o.maxBody == 0 {
		o.maxBody = 256 << 20
	}
	if o.proxy == nil {
		o.proxy = http.ProxyFromEnvironment
	}
	return o
}

// client is gofloor's HTTP client for the archive: no redirect followed, no
// compression asked for, its User-Agent on every request and on a proxy's
// CONNECT.
type client struct {
	o         clientOptions // after withDefaults
	userAgent string
	transport *http.Transport
	http      *http.Client
}

// newClient is a client with o's settings after withDefaults. Like Go's
// default client, it keeps Go's dial and TLS handshake limits and speaks
// HTTP/2.
func newClient(userAgent string, o clientOptions) *client {
	o = o.withDefaults()
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		// Go's default transport is an *http.Transport; a value of another
		// type would be a transport this client cannot set its limits on, so
		// the run stops rather than sending requests with none.
		panic("osv: http.DefaultTransport is not an *http.Transport")
	}
	t := defaultTransport.Clone()
	t.Proxy = o.proxy
	t.ResponseHeaderTimeout = o.headerTimeout
	t.DisableCompression = true
	t.ProxyConnectHeader = http.Header{"User-Agent": {userAgent}}
	if o.roots != nil {
		t.TLSClientConfig = &tls.Config{RootCAs: o.roots}
	}
	return &client{
		o:         o,
		userAgent: userAgent,
		transport: t,
		http: &http.Client{
			Transport: t,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// do sends a request with no body and returns the answer when its status is
// 200; otherwise Go's error, or "<method> <address> answered <status>".
func (c *client) do(ctx context.Context, method, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close() // the status is refused regardless
		return nil, fmt.Errorf("%s %s answered %s", method, address, resp.Status)
	}
	return resp, nil
}

// head sends HEAD and returns the answer's header. Errors: the request failed
// (Go's error), or the status is not 200: "HEAD <address> answered <status>".
func (c *client) head(ctx context.Context, address string) (http.Header, error) {
	resp, err := c.do(ctx, http.MethodHead, address)
	if err != nil {
		return nil, err
	}
	_ = resp.Body.Close() // HEAD reads no body
	return resp.Header, nil
}

// get sends GET, copies the body to w and returns the answer's header. Errors:
// as head; the body could not be taken whole and as sent ("Fixed texts", the
// refusals of the client); or ctx's cause when it ends, but only once the
// answer's headers have come: before them it is Go's error, and refresh maps
// the time limit for both requests.
func (c *client) get(ctx context.Context, address string, w io.Writer) (http.Header, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	resp, err := c.do(ctx, http.MethodGet, address)
	if err != nil {
		return nil, err
	}
	// The body is read and the copy's error is returned first.
	defer func() { _ = resp.Body.Close() }()
	for _, v := range resp.Header.Values("Content-Encoding") {
		if !strings.EqualFold(v, "identity") {
			return nil, fmt.Errorf("GET %s answered with Content-Encoding %s", address, v)
		}
	}
	idle := c.o.idleTimeout
	timer := time.AfterFunc(idle, func() {
		cancel(fmt.Errorf("no byte of the body came for %v", idle))
	})
	defer timer.Stop()
	body := &idleReader{r: resp.Body, timer: timer, idle: idle}
	n, err := io.Copy(w, io.LimitReader(body, c.o.maxBody+1))
	if err != nil {
		// Over HTTP/2 the read says only "context canceled" (tried on go1.26.0 and go1.27.3).
		if cause := context.Cause(ctx); cause != nil {
			return nil, cause
		}
		return nil, err
	}
	if n > c.o.maxBody {
		return nil, fmt.Errorf("the body of GET %s is larger than %d bytes", address, c.o.maxBody)
	}
	return resp.Header, nil
}

// idleReader reads r and starts timer again for idle after each read that
// returns bytes.
type idleReader struct {
	r     io.Reader
	timer *time.Timer
	idle  time.Duration
}

func (ir *idleReader) Read(p []byte) (int, error) {
	n, err := ir.r.Read(p)
	if n > 0 {
		ir.timer.Reset(ir.idle)
	}
	return n, err
}

// proxyFor is the proxy a request to address goes through, as its scheme,
// host and port, with no user information (P17); "" when it goes direct, and
// also when the request cannot be built or the proxy function fails, since
// such a request reaches no proxy.
func (c *client) proxyFor(address string) string {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
	if err != nil {
		return ""
	}
	u, err := c.transport.Proxy(req)
	if err != nil || u == nil {
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
}
