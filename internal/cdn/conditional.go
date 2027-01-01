package cdn

import (
	"net/http"
	"strings"

	"blobgate/internal/objects"
)

func isConditional(r *http.Request) bool {
	return r.Header.Get("If-None-Match") != "" || r.Header.Get("If-Modified-Since") != ""
}

// notModified tells whether the client already has this version. If-None-Match
// takes precedence over If-Modified-Since.
func notModified(r *http.Request, f *objects.File) bool {
	if match := r.Header.Get("If-None-Match"); match != "" {
		for tag := range strings.SplitSeq(match, ",") {
			tag = strings.TrimPrefix(strings.TrimSpace(tag), "W/")
			if tag == "*" || tag == f.ETag {
				return true
			}
		}
		return false
	}
	since, err := http.ParseTime(r.Header.Get("If-Modified-Since"))
	if err != nil || f.Modified.IsZero() {
		return false
	}
	return f.Modified.Unix() <= since.Unix()
}
