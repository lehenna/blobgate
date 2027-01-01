package cdn

import (
	"sync"
	"time"

	"blobgate/internal/objects"
)

const (
	// metaTTL bounds how long a change made directly in the bucket takes to show.
	metaTTL    = time.Minute
	maxEntries = 10_000
)

type metaKey struct {
	bucket int64
	key    string
}

type metaEntry struct {
	file  objects.File
	until time.Time
}

// metaCache remembers each file's version to answer 304 without going to S3.
type metaCache struct {
	mu  sync.Mutex
	m   map[metaKey]metaEntry
	gen uint64 // changes with every write
	now func() time.Time
}

func newMetaCache() *metaCache { return &metaCache{m: map[metaKey]metaEntry{}, now: time.Now} }

// get returns the stored data or asks load for it and keeps it.
func (c *metaCache) get(k metaKey, load func() (*objects.File, error)) (*objects.File, error) {
	c.mu.Lock()
	e, ok := c.m[k]
	gen := c.gen
	c.mu.Unlock()
	if ok && c.now().Before(e.until) {
		return &e.file, nil
	}
	f, err := load()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gen != gen { // something was written while reading: it may already be stale
		return f, nil
	}
	if len(c.m) >= maxEntries {
		clear(c.m)
	}
	c.m[k] = metaEntry{*f, c.now().Add(metaTTL)}
	return f, nil
}

func (c *metaCache) forget(k metaKey) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen++
	delete(c.m, k)
}
