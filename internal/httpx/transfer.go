package httpx

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"blobgate/internal/domain"
	"blobgate/internal/objects"
)

// idle is the longest a transfer may go without progress. There is no total
// limit, so large files on slow connections are not cut off.
const idle = 60 * time.Second

type idleReader struct {
	r  io.Reader
	rc *http.ResponseController
}

func (i idleReader) Read(p []byte) (int, error) {
	_ = i.rc.SetReadDeadline(time.Now().Add(idle))
	return i.r.Read(p)
}

type idleWriter struct {
	w  io.Writer
	rc *http.ResponseController
}

func (i idleWriter) Write(p []byte) (int, error) {
	_ = i.rc.SetWriteDeadline(time.Now().Add(idle))
	return i.w.Write(p)
}

// Source reads the files of an app.
type Source interface {
	Get(ctx context.Context, a domain.App, path, rng string) (*objects.File, error)
	Head(ctx context.Context, a domain.App, path string) (*objects.File, error)
}

// Sink writes and deletes the files of an app.
type Sink interface {
	Put(ctx context.Context, a domain.App, path, contentType string, body io.Reader, size int64) error
	Delete(ctx context.Context, a domain.App, path string) error
}

// Change identifies who modifies a file, for the log.
type Change struct {
	Via  string // "api" or "panel"
	User domain.User
	App  domain.App
	Path string
}

func (c Change) log(msg string) {
	slog.Info(msg, "via", c.Via, "user", c.User.Username, "app", c.App.Slug, "path", c.Path)
}

// Save stores the body of a request as a file.
func Save(w http.ResponseWriter, r *http.Request, dst Sink, c Change) error {
	rc := http.NewResponseController(w)
	err := dst.Put(r.Context(), c.App, c.Path, r.Header.Get("Content-Type"), idleReader{r.Body, rc}, r.ContentLength)
	if err != nil {
		w.Header().Set("Connection", "close") // the body may have been left halfway
		return err
	}
	_ = rc.SetReadDeadline(time.Time{})
	c.log("file saved")
	return nil
}

// Remove deletes a file.
func Remove(ctx context.Context, dst Sink, c Change) error {
	if err := dst.Delete(ctx, c.App, c.Path); err != nil {
		return err
	}
	c.log("file deleted")
	return nil
}

// Send answers with a file. It only returns an error if nothing has been sent yet.
func Send(w http.ResponseWriter, r *http.Request, src Source, a domain.App, path, cacheControl string) error {
	f, err := open(r, src, a, path)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", f.ContentType)
	h.Set("Content-Length", strconv.FormatInt(f.Size, 10))
	h.Set("Accept-Ranges", "bytes")
	h.Set("X-Content-Type-Options", "nosniff")
	SetValidators(h, f, cacheControl)
	status := http.StatusOK
	if f.ContentRange != "" {
		h.Set("Content-Range", f.ContentRange)
		status = http.StatusPartialContent
	}
	w.WriteHeader(status)
	if f.Body == nil {
		return nil
	}
	defer f.Body.Close()
	rc := http.NewResponseController(w)
	if _, err := io.Copy(idleWriter{w, rc}, f.Body); err != nil {
		if r.Context().Err() == nil {
			slog.Warn("download interrupted", "app", a.Slug, "error", err)
		}
		panic(http.ErrAbortHandler) // so the client notices the file is incomplete
	}
	_ = rc.SetWriteDeadline(time.Time{}) // the connection can be reused
	return nil
}

// SetValidators sets the headers a client uses to keep and revalidate a file.
func SetValidators(h http.Header, f *objects.File, cacheControl string) {
	h.Set("Cache-Control", cacheControl)
	if f.ETag != "" {
		h.Set("ETag", f.ETag)
	}
	if !f.Modified.IsZero() {
		h.Set("Last-Modified", f.Modified.UTC().Format(http.TimeFormat))
	}
}

func open(r *http.Request, src Source, a domain.App, path string) (*objects.File, error) {
	if r.Method == http.MethodHead {
		return src.Head(r.Context(), a, path)
	}
	return src.Get(r.Context(), a, path, r.Header.Get("Range"))
}
