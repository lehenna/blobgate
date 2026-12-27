// Package s3test es un S3 simulado en memoria para pruebas y desarrollo.
package s3test

import (
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type object struct {
	data []byte
	size int64
	ct   string
	mod  time.Time
}

type Server struct {
	mu      sync.Mutex
	objects map[string]object // clave: bucket/clave
	uploads map[string]map[int]object
	cts     map[string]string
	next    int
	Aborted int
	// Discard guarda solo tamaños, para medir memoria con archivos grandes.
	Discard bool
	// AccessKey, si no está vacía, es la única aceptada.
	AccessKey string
}

func New() *Server {
	return &Server{objects: map[string]object{}, uploads: map[string]map[int]object{}, cts: map[string]string{}}
}

// Keys devuelve las claves guardadas como "bucket/clave", ordenadas.
func (s *Server) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.keys()
}

func (s *Server) keys() []string {
	out := []string{}
	for k := range s.objects {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (s *Server) Size(key string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.objects[key].size
}

func (s *Server) Stats() (pending, aborted int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.uploads), s.Aborted
}

func (s *Server) read(r *http.Request) (object, error) {
	o := object{ct: r.Header.Get("Content-Type"), mod: time.Now()}
	var err error
	if s.Discard {
		o.size, err = io.Copy(io.Discard, r.Body)
	} else {
		o.data, err = io.ReadAll(r.Body)
		o.size = int64(len(o.data))
	}
	return o, err
}

func fail(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	fmt.Fprintf(w, "<Error><Code>%s</Code><Message>%s</Message></Error>", code, code)
}

func etag(o object) string { return fmt.Sprintf(`"%x"`, md5.Sum(o.data)) }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.AccessKey != "" && !strings.Contains(r.Header.Get("Authorization"), "Credential="+s.AccessKey+"/") {
		fail(w, 403, "InvalidAccessKeyId")
		return
	}
	full := strings.TrimPrefix(r.URL.Path, "/")
	bucket, key, _ := strings.Cut(full, "/")
	q := r.URL.Query()
	var body object
	if r.Method == http.MethodPut {
		var err error
		if body, err = s.read(r); err != nil {
			fail(w, 400, "IncompleteBody")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case key == "" && r.Method == http.MethodGet:
		s.list(w, bucket, q.Get("prefix"), q.Get("delimiter"), q.Get("continuation-token"), q.Get("max-keys"))
	case r.Method == http.MethodPost && q.Has("uploads"):
		s.next++
		id := strconv.Itoa(s.next)
		s.uploads[id], s.cts[id] = map[int]object{}, r.Header.Get("Content-Type")
		fmt.Fprintf(w, "<InitiateMultipartUploadResult><UploadId>%s</UploadId></InitiateMultipartUploadResult>", id)
	case r.Method == http.MethodPut && q.Has("uploadId"):
		n, _ := strconv.Atoi(q.Get("partNumber"))
		s.uploads[q.Get("uploadId")][n] = body
		w.Header().Set("ETag", etag(body))
	case r.Method == http.MethodPost && q.Has("uploadId"):
		id, o := q.Get("uploadId"), object{mod: time.Now()}
		for n := 1; n <= len(s.uploads[id]); n++ {
			o.data = append(o.data, s.uploads[id][n].data...)
			o.size += s.uploads[id][n].size
		}
		o.ct = s.cts[id]
		s.objects[full] = o
		delete(s.uploads, id)
		fmt.Fprint(w, "<CompleteMultipartUploadResult></CompleteMultipartUploadResult>")
	case r.Method == http.MethodDelete && q.Has("uploadId"):
		delete(s.uploads, q.Get("uploadId"))
		s.Aborted++
		w.WriteHeader(204)
	case r.Method == http.MethodPut:
		s.objects[full] = body
		w.Header().Set("ETag", etag(body))
	case r.Method == http.MethodDelete:
		delete(s.objects, full)
		w.WriteHeader(204)
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		s.get(w, r, full)
	default:
		fail(w, 501, "NotImplemented")
	}
}

func (s *Server) get(w http.ResponseWriter, r *http.Request, full string) {
	o, ok := s.objects[full]
	if !ok {
		fail(w, 404, "NoSuchKey")
		return
	}
	h := w.Header()
	h.Set("Content-Type", o.ct)
	h.Set("ETag", etag(o))
	h.Set("Last-Modified", o.mod.UTC().Format(http.TimeFormat))
	data := o.data
	if rng := strings.TrimPrefix(r.Header.Get("Range"), "bytes="); rng != "" {
		a, b, _ := strings.Cut(rng, "-")
		from, err := strconv.Atoi(a)
		to, err2 := strconv.Atoi(b)
		if err2 != nil || to >= len(data) {
			to = len(data) - 1
		}
		if err != nil || from >= len(data) {
			fail(w, 416, "InvalidRange")
			return
		}
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, to, len(data)))
		data = data[from : to+1]
		h.Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(206)
	} else {
		h.Set("Content-Length", strconv.Itoa(len(data)))
	}
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

func (s *Server) list(w http.ResponseWriter, bucket, prefix, delim, after, max string) {
	type content struct {
		Key          string
		Size         int64
		ETag         string
		LastModified string
	}
	type common struct{ Prefix string }
	var out struct {
		XMLName               xml.Name `xml:"ListBucketResult"`
		IsTruncated           bool
		NextContinuationToken string `xml:",omitempty"`
		Contents              []content
		CommonPrefixes        []common
	}
	limit, err := strconv.Atoi(max)
	if err != nil {
		limit = 1000
	}
	last := ""
	for _, k := range s.keys() {
		key, ok := strings.CutPrefix(k, bucket+"/")
		if !ok || !strings.HasPrefix(key, prefix) {
			continue
		}
		item, folder := key, false
		if i := strings.Index(key[len(prefix):], "/"); delim != "" && i >= 0 {
			item, folder = key[:len(prefix)+i+1], true
		}
		if item <= after || item == last {
			continue
		}
		if len(out.Contents)+len(out.CommonPrefixes) == limit {
			out.IsTruncated, out.NextContinuationToken = true, last
			break
		}
		last = item
		if folder {
			out.CommonPrefixes = append(out.CommonPrefixes, common{item})
		} else {
			o := s.objects[k]
			out.Contents = append(out.Contents, content{key, o.size, etag(o), o.mod.UTC().Format(time.RFC3339)})
		}
	}
	w.Header().Set("Content-Type", "application/xml")
	_ = xml.NewEncoder(w).Encode(out)
}
