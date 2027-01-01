// Package release looks up the latest published version. Only when asked:
// Blobgate calls nowhere on its own.
package release

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"blobgate/internal/fault"
)

// Latest is GitHub's API with the latest version.
const Latest = "https://api.github.com/repos/lehenna/blobgate/releases/latest"

const ErrCheck = fault.Rule("could not check for a new version: verify the server's internet access")

type Checker struct {
	URL    string
	Client http.Client
}

func New(url string) *Checker {
	return &Checker{url, http.Client{Timeout: 10 * time.Second}}
}

// Latest returns the latest version, without the leading "v".
func (c *Checker) Latest(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := c.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w (%w)", ErrCheck, err)
	}
	defer res.Body.Close()
	var out struct {
		Tag string `json:"tag_name"`
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w (%s)", ErrCheck, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.Tag == "" {
		return "", ErrCheck
	}
	return strings.TrimPrefix(out.Tag, "v"), nil
}
