package panel

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"blobgate/internal/auth"
	"blobgate/internal/config"
	"blobgate/internal/domain"
	"blobgate/internal/objects"
	"blobgate/internal/release"
	"blobgate/internal/s3test"
	"blobgate/internal/settings"
	"blobgate/internal/store"
	"blobgate/internal/store/storetest"
)

const pw = "contraseña-de-prueba"

type env struct {
	t    *testing.T
	st   *store.Store
	s3   *s3test.Server
	url  string
	s3ep string
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) *env {
	t.Helper()
	st := storetest.Open(t)
	c, _ := auth.NewCipher("prueba")
	fake := s3test.New()
	up := httptest.NewServer(fake)
	ui := fstest.MapFS{"index.html": {Data: []byte("<title>UI</title>")}, "assets/a-123.js": {Data: []byte("1")}}
	options, err := settings.New(context.Background(), st, settings.Values{CDN: true, MaxUploads: 4})
	check(t, err)
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"tag_name":"v9.9.9"}`) }))
	t.Cleanup(github.Close)
	h, err := New(Deps{Config: &config.Config{}, Store: st, Storage: objects.New(st, c, 4), Cipher: c, Settings: options,
		Releases: release.New(github.URL), Version: "1.0.0", UI: ui})
	check(t, err)
	srv := httptest.NewServer(h)
	t.Cleanup(func() { srv.Close(); up.Close(); st.Close() })
	hash, err := auth.HashPassword(pw)
	check(t, err)
	for _, u := range []domain.User{{Username: "admin", Admin: true}, {Username: "gestora"}, {Username: "ana"}} {
		u.PasswordHash = hash
		_, err := st.CreateUser(context.Background(), u)
		check(t, err)
	}
	return &env{t, st, fake, srv.URL, up.URL}
}

type client struct {
	e *env
	c *http.Client
}

func (e *env) anon() client {
	jar, _ := cookiejar.New(nil)
	return client{e, &http.Client{Jar: jar}}
}

func (e *env) login(user string) client {
	e.t.Helper()
	c := e.anon()
	c.want(200, "POST", "/api/login", map[string]string{"username": user, "password": pw})
	return c
}

func (c client) do(method, path string, body any, hdr ...string) (*http.Response, string) {
	c.e.t.Helper()
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = strings.NewReader(b)
	default:
		j, _ := json.Marshal(b)
		r = strings.NewReader(string(j))
	}
	req, err := http.NewRequest(method, c.e.url+path, r)
	check(c.e.t, err)
	for i := 0; i < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := c.c.Do(req)
	check(c.e.t, err)
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	check(c.e.t, err)
	return res, string(b)
}

func (c client) want(status int, method, path string, body any, hdr ...string) string {
	c.e.t.Helper()
	res, b := c.do(method, path, body, hdr...)
	if res.StatusCode != status {
		c.e.t.Errorf("%s %s = %d %s, se esperaba %d", method, path, res.StatusCode, b, status)
	}
	return b
}

type m = map[string]any

func TestFullFlow(t *testing.T) {
	e := setup(t)
	a := e.login("admin")
	a.want(201, "POST", "/api/buckets", m{"name": "OVH", "endpoint": e.s3ep, "region": "gra", "bucket": "b", "accessKey": "AK", "secret": "SECRETO", "pathStyle": true})
	if b := a.want(200, "GET", "/api/buckets", nil); strings.Contains(b, "SECRETO") || !strings.Contains(b, `"pathStyle":true`) {
		t.Error("lista de buckets", b)
	}
	if b := a.want(200, "POST", "/api/buckets/1/test", nil); !strings.Contains(b, `"ok":true`) {
		t.Error(b)
	}
	if k := e.s3.Keys(); len(k) != 0 {
		t.Error("la prueba de conexión dejó archivos", k)
	}
	for _, s := range []string{"tienda", "blog"} {
		a.want(201, "POST", "/api/apps", m{"slug": s, "name": "App " + s, "bucketId": 1})
	}
	if b := a.want(422, "POST", "/api/apps", m{"slug": "x", "bucketId": 1, "prefix": "tienda/fotos"}); !strings.Contains(b, "overlaps") {
		t.Error(b)
	}
	a.want(422, "DELETE", "/api/buckets/1", nil)
	a.want(204, "PUT", "/api/users/2/grants/tienda", m{"manage": true})
	if b := a.want(200, "GET", "/api/users/2", nil); !strings.Contains(b, `"manage":true`) {
		t.Error(b)
	}

	// La gestora reparte acceso en su app, sin poder conceder "manage".
	g := e.login("gestora")
	g.want(204, "PUT", "/api/apps/tienda/access/ana", m{"read": true, "write": true, "manage": true})
	g.want(422, "PUT", "/api/apps/tienda/access/nadie", m{"read": true})
	g.want(404, "PUT", "/api/apps/blog/access/ana", m{"read": true})

	u := e.login("ana")
	if b := u.want(200, "GET", "/api/apps", nil); !strings.Contains(b, "App tienda") || strings.Contains(b, "blog") || strings.Contains(b, "OVH") {
		t.Error("ana debe ver solo tienda y sin datos del bucket:", b)
	}
	u.want(403, "PUT", "/api/apps/tienda/access/ana", m{"delete": true})
	u.want(403, "GET", "/api/apps/tienda/access", nil)

	obj := "/api/apps/tienda/object?path=" + url.QueryEscape(`d/<b>"x".html`)
	u.want(201, "PUT", obj, "<script>1</script>", "Content-Type", "text/html")
	u.want(400, "PUT", "/api/apps/tienda/object?path=../blog/x", "x")
	u.want(404, "PUT", "/api/apps/blog/object?path=x", "x")
	res, _ := u.do("GET", obj, nil)
	if !strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("la descarga podría ejecutarse en el panel", res.Header)
	}
	u.want(403, "DELETE", obj, nil)

	a.want(204, "PATCH", "/api/apps/tienda", m{"active": false})
	u.want(404, "GET", "/api/apps/tienda/files", nil)
	a.want(204, "DELETE", "/api/apps/tienda", nil)
	if len(e.s3.Keys()) != 1 {
		t.Error("eliminar una app no debe tocar los archivos")
	}
}

// Todas las rutas de administración deben rechazar a quien no es admin.
func TestAdminOnly(t *testing.T) {
	e := setup(t)
	u, anon := e.login("ana"), e.anon()
	for _, x := range [][2]string{
		{"POST", "/api/apps"}, {"PATCH", "/api/apps/x"}, {"DELETE", "/api/apps/x"},
		{"GET", "/api/users"}, {"POST", "/api/users"}, {"GET", "/api/users/1"}, {"PATCH", "/api/users/3"}, {"DELETE", "/api/users/1"},
		{"PUT", "/api/users/1/password"}, {"PUT", "/api/users/3/grants/x"}, {"POST", "/api/users/1/tokens"}, {"DELETE", "/api/users/1/tokens/1"},
		{"GET", "/api/buckets"}, {"POST", "/api/buckets"}, {"POST", "/api/buckets/1/test"}, {"PUT", "/api/buckets/1/credentials"}, {"DELETE", "/api/buckets/1"},
	} {
		u.want(403, x[0], x[1], m{"admin": true})
		anon.want(401, x[0], x[1], m{"admin": true})
	}
	anon.want(401, "GET", "/api/apps", nil)
}

func TestTokens(t *testing.T) {
	e := setup(t)
	a := e.login("admin")
	var out struct{ Token string }
	check(t, json.Unmarshal([]byte(a.want(201, "POST", "/api/users/3/tokens", m{"name": "t", "days": 30})), &out))
	if u, err := e.st.UserByToken(context.Background(), auth.HashToken(out.Token)); err != nil || u.Username != "ana" {
		t.Fatal(u, err)
	}
	if b := a.want(200, "GET", "/api/users/3", nil); strings.Contains(b, out.Token) || !strings.Contains(b, `"name":"t"`) {
		t.Error("el token se vuelve a mostrar o no aparece en la lista")
	}
	a.want(422, "POST", "/api/users/3/tokens", m{"name": "", "days": 0})
	a.want(422, "POST", "/api/users/3/tokens", m{"name": "x", "days": -1})
	e.login("gestora").want(404, "DELETE", "/api/account/tokens/1", nil) // token ajeno
	e.login("ana").want(204, "DELETE", "/api/account/tokens/1", nil)
}

func TestSessionSecurity(t *testing.T) {
	e := setup(t)
	a := e.login("admin")
	for _, method := range []string{"POST", "DELETE"} { // CSRF: petición desde otra web
		a.want(403, method, "/api/users/3", m{}, "Origin", "https://malo.test")
		a.want(403, method, "/api/users/3", m{}, "Sec-Fetch-Site", "cross-site")
	}
	a.want(422, "PATCH", "/api/users/1", m{"admin": false})
	a.want(422, "DELETE", "/api/users/1", nil)

	u, other := e.login("ana"), e.login("ana")
	u.want(422, "PUT", "/api/account/password", m{"current": "incorrecta", "password": pw + "2"})
	u.want(422, "PUT", "/api/account/password", m{"current": pw, "password": "corta"})
	u.want(204, "PUT", "/api/account/password", m{"current": pw, "password": pw + "2"})
	u.want(200, "GET", "/api/session", nil)
	other.want(401, "GET", "/api/session", nil)
	a.want(204, "PATCH", "/api/users/3", m{"active": false})
	u.want(401, "GET", "/api/session", nil)
	a.want(204, "POST", "/api/logout", nil)
	a.want(401, "GET", "/api/session", nil)
}

func TestLoginLimit(t *testing.T) {
	e := setup(t)
	c := e.anon()
	for range 8 {
		c.want(401, "POST", "/api/login", m{"username": "ana", "password": "incorrecta"})
	}
	c.want(429, "POST", "/api/login", m{"username": "ana", "password": pw})
	e.login("gestora") // los demás no quedan bloqueados
	_, err := e.st.CreateUser(context.Background(), domain.User{Username: "svc"})
	check(t, err)
	c.want(401, "POST", "/api/login", m{"username": "svc", "password": ""}) // "solo API"
}

func TestServesUI(t *testing.T) {
	e := setup(t)
	c := e.anon()
	for _, p := range []string{"/", "/apps/tienda", "/index.html"} {
		if b := c.want(200, "GET", p, nil); !strings.Contains(b, "UI") {
			t.Error(p, b)
		}
	}
	res, _ := c.do("GET", "/assets/a-123.js", nil)
	if !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Error(res.Header)
	}
	c.want(404, "GET", "/assets/viejo.js", nil)
	c.want(404, "GET", "/api/nada", nil)
}

func TestCDNs(t *testing.T) {
	e := setup(t)
	admin := e.login("admin")
	admin.want(201, "POST", "/api/buckets", map[string]any{"name": "b", "endpoint": e.s3ep, "region": "x", "bucket": "b", "pathStyle": true, "accessKey": "AK", "secret": "SK"})
	admin.want(201, "POST", "/api/apps", map[string]any{"slug": "shop", "bucketId": 1})
	cdn := map[string]any{"slug": "web", "domain": "cdn.example.com", "mounts": []map[string]string{{"path": "/img/", "app": "shop", "folder": "public"}}}
	e.login("ana").want(403, "GET", "/api/cdns", nil)
	admin.want(201, "POST", "/api/cdns", cdn)
	admin.want(422, "POST", "/api/cdns", cdn) // identificador repetido
	cdn["slug"] = "otro"
	admin.want(422, "POST", "/api/cdns", cdn) // dominio repetido
	cdn["domain"], cdn["mounts"] = "", []map[string]string{{"app": "nope"}}
	admin.want(422, "POST", "/api/cdns", cdn)
	cdn["mounts"] = []map[string]string{{"app": "shop", "folder": "../x"}}
	admin.want(422, "POST", "/api/cdns", cdn)

	admin.want(204, "PUT", "/api/cdns/web", map[string]any{"cache": "revalidate", "rateLimit": 60, "mounts": []map[string]string{{"app": "shop"}}})
	_, body := admin.do("GET", "/api/cdns", nil)
	for _, part := range []string{`"listening":false`, `"enabled":true`, `"slug":"web"`, `"cache":"revalidate"`, `"burst":60`, `"mounts":[{"path":"","app":"shop","folder":""}]`} {
		if !strings.Contains(body, part) {
			t.Fatalf("falta %s en %s", part, body)
		}
	}
	admin.want(204, "DELETE", "/api/cdns/web", nil)
	admin.want(404, "DELETE", "/api/cdns/web", nil)
}

func TestSystem(t *testing.T) {
	e := setup(t)
	admin := e.login("admin")
	e.login("ana").want(403, "GET", "/api/system", nil)
	expect := func(method, path string, parts ...string) {
		t.Helper()
		_, body := admin.do(method, path, nil)
		for _, part := range parts {
			if !strings.Contains(body, part) {
				t.Fatalf("falta %s en %s", part, body)
			}
		}
	}
	expect("GET", "/api/system", `"version":"1.0.0"`, `"cdn":true`, `"custom":false`)
	expect("GET", "/api/system/latest", `"latest":"9.9.9"`)
	admin.want(422, "PUT", "/api/system/settings", map[string]any{"cdn": true, "maxUploads": 0})
	admin.want(204, "PUT", "/api/system/settings", map[string]any{"cdn": false, "maxUploads": 8, "trustedProxies": "10.0.0.1"})
	expect("GET", "/api/system", `"cdn":false`, `"maxUploads":8`, `"custom":true`)
	admin.want(204, "DELETE", "/api/system/settings", nil)
	expect("GET", "/api/system", `"maxUploads":4`, `"custom":false`)
}
