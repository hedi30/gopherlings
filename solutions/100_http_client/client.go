// http.Get(url) is fine for a quick script, but real code wants control:
//
//	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
//	resp, err := client.Do(req)
//	if err != nil { ... }        // network trouble, timeout, cancellation
//	defer resp.Body.Close()      // always, or connections leak
//
// Things that surprise newcomers:
//   - http.DefaultClient (used by http.Get) has NO timeout. A server that
//     never answers hangs your program forever. Give your own http.Client a
//     Timeout, and/or pass a context with a deadline.
//   - A 404 or a 500 is NOT an error for client.Do: err is nil, and you
//     must check resp.StatusCode yourself.
//   - The context is what makes a request cancellable. Accept it from the
//     caller instead of inventing one, so their deadline reaches the network.
//
// The tests talk to an httptest.Server - a real HTTP server on localhost, so
// no internet is needed. Fix NewClient and GetRepo.

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Repo is the part of a repository we care about.
type Repo struct {
	Name  string `json:"name"`
	Stars int    `json:"stars"`
}

// NewClient returns an HTTP client whose requests give up after timeout.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// GetRepo fetches baseURL + "/repos/" + name using c. It honours ctx, and
// any status other than 200 OK is an error.
func GetRepo(ctx context.Context, c *http.Client, baseURL, name string) (Repo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/repos/"+name, nil)
	if err != nil {
		return Repo{}, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return Repo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Repo{}, fmt.Errorf("get repo %s: unexpected status %s", name, resp.Status)
	}
	var r Repo
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Repo{}, fmt.Errorf("get repo %s: %w", name, err)
	}
	return r, nil
}
