package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"blobgate/internal/access"
	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/objects"
	"blobgate/internal/s3test"
	"blobgate/internal/store"
	"blobgate/internal/store/storetest"
)

type env struct {
	t   *testing.T
	st  *store.Store
	s3  *s3test.Server
	srv *httptest.Server
}

func setup(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	st := storetest.Open(t)
	c, _ := auth.NewCipher("test")
	fake := s3test.New()
	fake.AccessKey = "AK"
	up := httptest.NewServer(fake)
	check(t, st.CreateBucket(ctx, domain.Bucket{Name: "b", Endpoint: up.URL, Region: "x", Bucket: "b", PathStyle: true, AccessKey: "AK", Secret: c.Encrypt("SK")}))
	for _, a := range []string{"a", "b"} {
		check(t, st.CreateApp(ctx, domain.App{Slug: a, BucketID: 1, Prefix: "apps/" + a}))
	}
	srv := httptest.NewServer(New(st, objects.New(st, c, 4)))
	t.Cleanup(func() { srv.Close(); up.Close(); st.Close() })
	return &env{t, st, fake, srv}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// token creates an "API only" user with permissions on app a.
func (e *env) token(p access.Perm) string {
	ctx := context.Background()
	tok := auth.TokenPrefix + auth.RandomString()
	id, err := e.st.CreateUser(ctx, domain.User{Username: "u" + tok[3:20]})
	check(e.t, err)
	if p.Any() {
		check(e.t, e.st.SetGrant(ctx, id, 1, p, false))
	}
	check(e.t, e.st.CreateToken(ctx, id, "t", auth.HashToken(tok), "", 0))
	return tok
}

func (e *env) do(method, path, tok, body string, hdr ...string) (*http.Response, string) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.srv.URL+path, strings.NewReader(body))
	check(e.t, err)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	for i := 0; i < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	check(e.t, err)
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	check(e.t, err)
	return res, string(b)
}

func (e *env) status(want int, method, path, tok, body string) {
	e.t.Helper()
	if res, b := e.do(method, path, tok, body); res.StatusCode != want {
		e.t.Errorf("%s %s = %d %s, expected %d", method, path, res.StatusCode, b, want)
	}
}

func TestPermissionMatrix(t *testing.T) {
	e := setup(t)
	const obj = "/v1/apps/a/objects/f.txt"
	e.status(201, "PUT", obj, e.token(access.All), "hello")
	for i := range 16 {
		p := access.Perm{Read: i&1 != 0, Write: i&2 != 0, Delete: i&4 != 0, Manage: i&8 != 0}
		tok := e.token(p)
		code := func(ok bool, good int) int {
			if !p.Any() {
				return 404
			}
			if ok {
				return good
			}
			return 403
		}
		e.status(code(p.Read, 200), "GET", obj, tok, "")
		e.status(code(p.Read, 200), "HEAD", obj, tok, "")
		e.status(code(p.Read, 200), "GET", "/v1/apps/a/objects", tok, "")
		e.status(code(p.Write, 201), "PUT", obj, tok, "hello")
		e.status(code(p.Delete, 204), "DELETE", "/v1/apps/a/objects/other", tok, "")
		e.status(404, "GET", "/v1/apps/b/objects", tok, "")
		e.status(404, "PUT", "/v1/apps/b/objects/x", tok, "x")
	}
}

func TestUnauthorized(t *testing.T) {
	e := setup(t)
	for _, tok := range []string{"", "x", "bg_fake"} {
		e.status(401, "GET", "/v1/me", tok, "")
		e.status(401, "PUT", "/v1/apps/a/objects/x", tok, "x")
	}
	e.status(200, "GET", "/healthz", "", "")
}

func TestPathsStayInsideApp(t *testing.T) {
	e := setup(t)
	tok := e.token(access.All)
	for _, p := range []string{"%2e%2e/b/x", "%2e%2e%2fb%2fx", "x/%2e%2e/%2e%2e/b/x", "../b/x", "..%5cb", "a%00b", "a//b", "a%2f%2fb", "dir/", "%2fx"} {
		// Direct connection: Go's client would clean the path before sending it.
		c, err := net.Dial("tcp", e.srv.Listener.Addr().String())
		check(t, err)
		fmt.Fprintf(c, "PUT /v1/apps/a/objects/%s HTTP/1.1\r\nHost: x\r\nAuthorization: Bearer %s\r\nContent-Length: 1\r\nConnection: close\r\n\r\nx", p, tok)
		res, err := http.ReadResponse(bufio.NewReader(c), nil)
		check(t, err)
		c.Close()
		if res.StatusCode < 300 {
			t.Errorf("%s accepted (%d)", p, res.StatusCode)
		}
	}
	if k := e.s3.Keys(); len(k) != 0 {
		t.Fatal("something was stored:", k)
	}
	e.status(400, "GET", "/v1/apps/a/objects?prefix=../b", tok, "")
}

func TestRoundTrip(t *testing.T) {
	e := setup(t)
	tok := e.token(access.All)
	path := "/v1/apps/a/objects/photos/caf%C3%A9%20%25%23%3F.txt"
	if res, b := e.do("PUT", path, tok, "0123456789", "Content-Type", "text/plain"); res.StatusCode != 201 {
		t.Fatal(b)
	}
	e.status(201, "PUT", "/v1/apps/a/objects/root", tok, "")
	e.status(201, "PUT", "/v1/apps/a/objects/zeta", tok, "z")
	if k := e.s3.Keys(); !reflect.DeepEqual(k, []string{"b/apps/a/photos/café %#?.txt", "b/apps/a/root", "b/apps/a/zeta"}) {
		t.Fatal(k)
	}
	res, b := e.do("GET", path, tok, "")
	if b != "0123456789" || res.Header.Get("Content-Type") != "text/plain" || res.Header.Get("ETag") == "" {
		t.Fatal(b, res.Header)
	}
	res, b = e.do("GET", path, tok, "", "Range", "bytes=2-4")
	if res.StatusCode != 206 || b != "234" || res.Header.Get("Content-Range") != "bytes 2-4/10" {
		t.Fatal(res.StatusCode, b)
	}
	if res, _ = e.do("GET", path, tok, "", "Range", "bytes=50-"); res.StatusCode != 416 {
		t.Fatal(res.StatusCode)
	}
	if res, _ = e.do("HEAD", path, tok, ""); res.ContentLength != 10 {
		t.Fatal(res.ContentLength)
	}
	// Paging by folders: one folder and two files, one at a time.
	var seen []string
	cursor := ""
	for range 3 {
		var l objects.Listing
		_, b = e.do("GET", "/v1/apps/a/objects?limit=1&cursor="+cursor, tok, "")
		check(t, json.Unmarshal([]byte(b), &l))
		seen = append(seen, l.Folders...)
		for _, o := range l.Objects {
			seen = append(seen, o.Path)
		}
		cursor = l.Next
	}
	if !reflect.DeepEqual(seen, []string{"photos/", "root", "zeta"}) || cursor != "" {
		t.Fatal(seen, cursor)
	}
	if _, b = e.do("GET", "/v1/apps/a/objects?recursive=true", tok, ""); !strings.Contains(b, "photos/café") {
		t.Fatal(b)
	}
	e.status(204, "DELETE", path, tok, "")
	e.status(404, "GET", path, tok, "")
}

func TestPartBoundaries(t *testing.T) {
	e := setup(t)
	tok := e.token(access.All)
	const part = 8 << 20
	for _, n := range []int{0, 1, part - 1, part, part + 1, 2 * part} {
		data := bytes.Repeat([]byte("0123456789abcdef!"), n/17+1)[:n]
		for _, known := range []bool{true, false} {
			var body io.Reader = bytes.NewReader(data)
			if !known {
				body = io.MultiReader(body) // hides the size: chunked
			}
			req, _ := http.NewRequest("PUT", e.srv.URL+"/v1/apps/a/objects/f", body)
			req.Header.Set("Authorization", "Bearer "+tok)
			res, err := http.DefaultClient.Do(req)
			check(t, err)
			res.Body.Close()
			_, got := e.do("GET", "/v1/apps/a/objects/f", tok, "")
			if res.StatusCode != 201 || got != string(data) {
				t.Errorf("size %d (known=%v): status %d, %d bytes returned", n, known, res.StatusCode, len(got))
			}
		}
	}
}

// A cut upload must not leave a truncated file or loose parts.
func TestInterruptedUpload(t *testing.T) {
	e := setup(t)
	tok := e.token(access.All)
	for _, hdr := range []string{"Content-Length: 30000000", "Transfer-Encoding: chunked"} {
		for _, sent := range []int{1000, 9 << 20} {
			c, err := net.Dial("tcp", e.srv.Listener.Addr().String())
			check(t, err)
			fmt.Fprintf(c, "PUT /v1/apps/a/objects/f HTTP/1.1\r\nHost: x\r\nAuthorization: Bearer %s\r\n%s\r\n\r\n", tok, hdr)
			if strings.HasPrefix(hdr, "Transfer") {
				fmt.Fprintf(c, "%x\r\n", 30000000)
			}
			_, err = c.Write(make([]byte, sent))
			check(t, err)
			c.Close()
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		pending, aborted := e.s3.Stats()
		if pending == 0 && aborted == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("pending=%d aborted=%d", pending, aborted)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if k := e.s3.Keys(); len(k) != 0 {
		t.Fatal("truncated file stored:", k)
	}
}

type zeros struct{ n int64 }

func (z *zeros) Read(p []byte) (int, error) {
	if z.n == 0 {
		return 0, io.EOF
	}
	n := min(int64(len(p)), z.n)
	z.n -= n
	return int(n), nil
}

// A 1 GiB upload must use a small, constant amount of memory.
func TestLargeUploadMemory(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	e := setup(t)
	e.s3.Discard = true
	tok := e.token(access.All)
	runtime.GC()
	var base, m runtime.MemStats
	runtime.ReadMemStats(&base)
	var peak atomic.Uint64
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
				runtime.ReadMemStats(&m)
				peak.Store(max(peak.Load(), m.HeapInuse))
			}
		}
	}()
	const size = 1 << 30
	req, _ := http.NewRequest("PUT", e.srv.URL+"/v1/apps/a/objects/large", &zeros{size})
	req.ContentLength = size
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	check(t, err)
	res.Body.Close()
	close(stop)
	used := (int64(peak.Load()) - int64(base.HeapInuse)) >> 20
	t.Logf("peak extra memory: %d MiB", used)
	if res.StatusCode != 201 || e.s3.Size("b/apps/a/large") != size {
		t.Fatal(res.StatusCode, e.s3.Size("b/apps/a/large"))
	}
	if used > 64 {
		t.Errorf("too much memory: %d MiB", used)
	}
}
