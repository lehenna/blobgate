// Package release consulta la última versión publicada. Solo cuando se pide:
// Blobgate no llama a ningún sitio por su cuenta.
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

// Latest es la API de GitHub con la última versión.
const Latest = "https://api.github.com/repos/lehenna/blobgate/releases/latest"

const ErrCheck = fault.Rule("could not check for a new version: verify the server's internet access")

type Checker struct {
	URL    string
	Client http.Client
}

func New(url string) *Checker {
	return &Checker{url, http.Client{Timeout: 10 * time.Second}}
}

// Latest devuelve la última versión, sin la "v" inicial.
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
