// Package download loads files from addresses that strangers have chosen.
package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// ErrFailed means that the address gave us no file. The reason is only for the log.
var ErrFailed = errors.New("download failed")

// Client downloads files, but only from places that it may reach.
type Client struct {
	client http.Client
}

// New returns a client that asks allowed before each connection, also after a redirect.
func New(allowed func(netip.AddrPort) bool) *Client {
	dialer := net.Dialer{
		Timeout: 5 * time.Second,
		// Control runs when the name has become a number, right before the connection.
		Control: func(_, address string, _ syscall.RawConn) error {
			target, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if !allowed(target) {
				return fmt.Errorf("%s is not allowed", target)
			}
			return nil
		},
	}
	return &Client{http.Client{
		Timeout: 30 * time.Second, // for everything, also for reading the file
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			DisableKeepAlives:     true,
			DisableCompression:    true,
			ResponseHeaderTimeout: 10 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
		},
		CheckRedirect: func(_ *http.Request, before []*http.Request) error {
			if len(before) > 3 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}}
}

// Open starts a download. The caller must close the file, and limit how much it reads.
func (c *Client) Open(ctx context.Context, address string) (io.ReadCloser, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailed, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("%w: %q isn't an address on the web", ErrFailed, u.Redacted())
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailed, err)
	}
	req.Header.Set("User-Agent", "Pigura")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailed, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%w: %s answers %s", ErrFailed, u.Host, resp.Status)
	}
	return body{resp.Body}, nil
}

// body turns problems of the network into ErrFailed.
type body struct{ io.ReadCloser }

func (b body) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = fmt.Errorf("%w: %w", ErrFailed, err)
	}
	return n, err
}
