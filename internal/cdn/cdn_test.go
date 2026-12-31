package cdn

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/objects"
	"blobgate/internal/s3test"
	"blobgate/internal/store"
	"blobgate/internal/store/storetest"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type env struct {
	t     *testing.T
	st    *store.Store
	obj   *objects.Service
	url   string
	heads int

	policy *policy
}

type policy struct{ off bool }

func (p *policy) CDNEnabled() bool               { return !p.off }
func (p *policy) TrustedProxies() []netip.Prefix { return nil }

func setup(t *testing.T, c domain.CDN) *env {
	t.Helper()
	ctx := context.Background()
	st := storetest.Open(t)
	ciph, _ := auth.NewCipher("prueba")
	e := &env{t: t, st: st}
	fake := s3test.New()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			e.heads++
		}
		fake.ServeHTTP(w, r)
	}))
	check(t, st.CreateBucket(ctx, domain.Bucket{Name: "b", Endpoint: up.URL, Region: "x", Bucket: "b", PathStyle: true, AccessKey: "AK", Secret: ciph.Encrypt("SK")}))
	check(t, st.CreateApp(ctx, domain.App{Slug: "shop", BucketID: 1, Prefix: "shop"}))
	e.obj = objects.New(st, ciph, 4)
	e.policy = &policy{}
	h := New(st, e.obj, e.policy)
	e.obj.OnChange(h.Forget)
	check(t, st.CreateCDN(ctx, c))
	srv := httptest.NewServer(h)
	t.Cleanup(func() { srv.Close(); up.Close(); st.Close() })
	e.url = srv.URL
	e.put("public/img/logo.txt", "uno")
	e.put("secret.txt", "no")
	return e
}

func (e *env) put(path, body string) {
	e.t.Helper()
	app, err := e.st.App(context.Background(), "shop")
	check(e.t, err)
	check(e.t, e.obj.Put(context.Background(), app, path, "text/plain", strings.NewReader(body), int64(len(body))))
}

func (e *env) get(path, host string, hdr ...string) (*http.Response, string) {
	e.t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.url+path, nil)
	check(e.t, err)
	req.Host = host
	for i := 0; i < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	check(e.t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	check(e.t, err)
	return res, string(body)
}

func (e *env) want(status int, path, host string, hdr ...string) (*http.Response, string) {
	e.t.Helper()
	res, body := e.get(path, host, hdr...)
	if res.StatusCode != status {
		e.t.Fatalf("%s%s: %d, se esperaba %d (%s)", host, path, res.StatusCode, status, body)
	}
	return res, body
}

func web() domain.CDN {
	return domain.CDN{Slug: "web", Domain: "CDN.example.com", CORS: "*", Mounts: []domain.Mount{{Path: "assets", App: "shop", Folder: "public"}}}
}

func TestRouting(t *testing.T) {
	e := setup(t, web())
	for _, x := range [][2]string{{"/web/assets/img/logo.txt", "other.test"}, {"/assets/img/logo.txt", "cdn.example.com:8080"}} {
		res, body := e.want(200, x[0], x[1])
		if body != "uno" || res.Header.Get("Cache-Control") != "public, max-age=3600" || res.Header.Get("Access-Control-Allow-Origin") != "*" {
			t.Fatal(body, res.Header)
		}
	}
	// Nada fuera de lo montado, ni listados, ni saltos de carpeta.
	e.want(404, "/web/secret.txt", "other.test")
	e.want(404, "/web/assets/", "other.test")
	e.want(404, "/web/assets/img", "other.test")
	e.want(404, "/nope/assets/img/logo.txt", "other.test")
	e.want(400, "/web/assets/..%2fsecret.txt", "other.test")
	res, _ := e.want(404, "/web/assets/missing.txt", "other.test")
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("un error no debe guardarse", res.Header)
	}
	e.policy.off = true
	e.want(404, "/web/assets/img/logo.txt", "other.test")
	e.policy.off = false
	check(t, e.st.SetAppActive(context.Background(), "shop", false))
	e.want(404, "/web/assets/img/logo.txt", "other.test")
}

func TestRevalidation(t *testing.T) {
	c := web()
	c.Cache = domain.CacheRevalidate
	e := setup(t, c)
	const path = "/web/assets/img/logo.txt"
	res, _ := e.want(200, path, "x")
	tag := res.Header.Get("ETag")
	e.heads = 0
	for range 3 {
		res, body := e.want(304, path, "x", "If-None-Match", tag)
		if body != "" || res.Header.Get("Cache-Control") != "public, no-cache" {
			t.Fatal(body, res.Header)
		}
	}
	if e.heads != 1 {
		t.Fatalf("se consultó S3 %d veces, se esperaba 1", e.heads)
	}
	e.put("public/img/logo.txt", "otro") // el cambio se ve al momento
	if _, body := e.want(200, path, "x", "If-None-Match", tag); body != "otro" {
		t.Fatal(body)
	}
	if _, body := e.want(200, path, "x", "Range", "bytes=0-1", "If-Range", tag); body != "otro" {
		t.Fatal("un rango antiguo debe devolver el archivo entero", body)
	}
}

func TestRateLimit(t *testing.T) {
	c := web()
	c.RateLimit, c.Burst = 1, 2
	e := setup(t, c)
	e.want(200, "/web/assets/img/logo.txt", "x")
	e.want(200, "/web/assets/img/logo.txt", "x")
	res, _ := e.want(429, "/web/assets/img/logo.txt", "x")
	if res.Header.Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}
