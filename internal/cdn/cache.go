package cdn

import (
	"sync"
	"time"

	"blobgate/internal/objects"
)

const (
	// metaTTL acota cuánto tarda en verse un cambio hecho directamente en el bucket.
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

// metaCache recuerda la versión de cada archivo para responder 304 sin ir a S3.
type metaCache struct {
	mu  sync.Mutex
	m   map[metaKey]metaEntry
	gen uint64 // cambia con cada escritura
	now func() time.Time
}

func newMetaCache() *metaCache { return &metaCache{m: map[metaKey]metaEntry{}, now: time.Now} }

// get devuelve los datos guardados o los pide a load y los guarda.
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
	if c.gen != gen { // se escribió algo mientras se leía: podría ser ya antiguo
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
