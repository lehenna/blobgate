// Blobgate: pasarela ligera entre aplicaciones y almacenamiento S3.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blobgate/internal/api"
	"blobgate/internal/auth"
	"blobgate/internal/cdn"
	"blobgate/internal/config"
	"blobgate/internal/domain"
	"blobgate/internal/objects"
	"blobgate/internal/panel"
	"blobgate/internal/release"
	"blobgate/internal/settings"
	"blobgate/internal/store"
	"blobgate/web"
)

// version se fija al compilar: -ldflags "-X main.version=1.2.3".
var version = "dev"

const usage = `Usage: blobgate <command>

  serve                     starts the panel, the API and the CDN
  healthcheck               checks that the service responds
  reset-password <user>     generates and shows a new password
  migrate <destination>     copies the data to another database: a postgres:// URL or "sqlite"
  version                   shows the version`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"serve"}
	}
	var err error
	switch {
	case args[0] == "serve" && len(args) == 1:
		err = serve()
	case args[0] == "healthcheck" && len(args) == 1:
		err = healthcheck()
	case args[0] == "reset-password" && len(args) == 2:
		err = resetPassword(args[1])
	case args[0] == "migrate" && len(args) <= 2:
		err = migrate(args[1:])
	case args[0] == "version" && len(args) == 1:
		fmt.Println(version)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "blobgate:", err)
		os.Exit(1)
	}
}

// listener es un puerto del servicio y lo que responde en él.
type listener struct {
	name, addr string
	handler    http.Handler
}

// serve es el único sitio donde se unen las piezas concretas.
func serve() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	st, err := openStore(config.Database{DataDir: cfg.DataDir, URL: cfg.DatabaseURL})
	if err != nil {
		return err
	}
	defer st.Close()
	ciph, err := auth.NewCipher(cfg.MasterKey)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := st.CheckKey(ctx, ciph.Encrypt, ciph.Decrypt); err != nil {
		return err
	}
	if err := firstAdmin(ctx, st, cfg.AdminPassword); err != nil {
		return err
	}
	listeners, err := build(ctx, cfg, st, ciph)
	if err != nil {
		return err
	}
	if cfg.ExposedWithoutTLS() {
		slog.Warn("listening beyond localhost without known HTTPS: use a proxy with TLS and BLOBGATE_PUBLIC_URL, your own certificate or an encrypted network such as Tailscale")
	}
	slog.Info("blobgate", "version", version)
	go backups(ctx, st)
	return run(ctx, cfg, listeners)
}

// build crea lo que se atiende en cada puerto.
func build(ctx context.Context, cfg *config.Config, st *store.Store, ciph *auth.Cipher) ([]listener, error) {
	options, err := settings.New(ctx, st, settings.Values{CDN: true, MaxUploads: cfg.MaxUploads, TrustedProxies: cfg.TrustedProxiesList})
	if err != nil {
		return nil, err
	}
	obj := objects.New(st, ciph, cfg.MaxUploads)
	options.OnChange(func(v settings.Values) { obj.SetMaxUploads(v.MaxUploads) })
	site, err := panel.New(panel.Deps{Config: cfg, Store: st, Storage: obj, Cipher: ciph, Settings: options,
		Releases: release.New(release.Latest), Version: version, UI: web.Dist()})
	if err != nil {
		return nil, err
	}
	listeners := []listener{{"panel", cfg.PanelAddr, site}, {"api", cfg.APIAddr, api.New(st, obj)}}
	if cfg.CDNAddr == "" {
		return listeners, nil
	}
	public := cdn.New(st, obj, options)
	obj.OnChange(public.Forget)
	return append(listeners, listener{"cdn", cfg.CDNAddr, public}), nil
}

// run atiende todos los puertos hasta que uno falle o se pida parar.
func run(ctx context.Context, cfg *config.Config, listeners []listener) error {
	var servers []*http.Server
	errs := make(chan error, len(listeners))
	for _, l := range listeners {
		srv := server(l.addr, l.handler)
		ln, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			return err
		}
		servers = append(servers, srv)
		slog.Info("listening", "service", l.name, "address", ln.Addr().String(), "tls", cfg.TLSCert != "")
		go func() { errs <- accept(cfg, srv, ln) }()
	}

	var err error
	select {
	case err = <-errs:
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	end, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	for _, s := range servers {
		if e := s.Shutdown(end); e != nil {
			slog.Warn("transfers were still in progress", "error", e)
		}
	}
	return err
}

func accept(cfg *config.Config, srv *http.Server, ln net.Listener) error {
	if cfg.TLSCert != "" {
		return srv.ServeTLS(ln, cfg.TLSCert, cfg.TLSKey)
	}
	return srv.Serve(ln)
}

func server(addr string, h http.Handler) *http.Server {
	// Sin límite total: los archivos grandes tardan. httpx corta las transferencias paradas.
	return &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10,
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn)}
}

func firstAdmin(ctx context.Context, st *store.Store, password string) error {
	users, err := st.Users(ctx)
	if err != nil || len(users) > 0 {
		return err
	}
	if password == "" {
		return errors.New("first start: set BLOBGATE_ADMIN_PASSWORD to create the admin user")
	}
	h, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("BLOBGATE_ADMIN_PASSWORD: %w", err)
	}
	if _, err = st.CreateUser(ctx, domain.User{Username: "admin", PasswordHash: h, Admin: true}); err == nil {
		slog.Info("admin user created")
	}
	return err
}

func backups(ctx context.Context, st *store.Store) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := st.Backup(ctx, time.Now(), 7); err != nil && ctx.Err() == nil {
			slog.Error("database backup", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func healthcheck() error {
	addr := os.Getenv("BLOBGATE_API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:2563"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	scheme, client := "http", &http.Client{Timeout: 4 * time.Second}
	if os.Getenv("BLOBGATE_TLS_CERT") != "" {
		scheme = "https"
		// Es una llamada a este mismo servidor y el certificado es para el nombre público.
		client.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	}
	res, err := client.Get(scheme + "://" + net.JoinHostPort(host, port) + "/healthz")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("response %s", res.Status)
	}
	return nil
}

func openStore(db config.Database) (*store.Store, error) {
	if db.URL != "" {
		return store.OpenPostgres(db.URL)
	}
	return store.Open(db.DataDir)
}

// openExisting es openStore para los comandos sueltos: no crea un directorio
// vacío si se ejecutan en el sitio equivocado.
func openExisting() (*store.Store, config.Database, error) {
	db, err := config.LoadDatabase(os.Getenv)
	if err != nil {
		return nil, db, err
	}
	if db.URL == "" {
		if _, err := os.Stat(db.DataDir); err != nil {
			return nil, db, err
		}
	}
	st, err := openStore(db)
	return st, db, err
}

// migrate copia los datos de la base en uso a otra. La de origen no se toca.
func migrate(args []string) error {
	// La dirección lleva contraseña: también se puede dar por variable.
	target := os.Getenv("BLOBGATE_MIGRATE_TO")
	if len(args) == 1 {
		target = args[0]
	}
	if target != "sqlite" && !config.IsPostgresURL(target) {
		return errors.New(`say where to copy the data: a postgres:// URL or "sqlite"`)
	}
	from, db, err := openExisting()
	if err != nil {
		return err
	}
	defer from.Close()
	to := config.Database{DataDir: db.DataDir}
	if target != "sqlite" {
		to.URL = target
	}
	if to.URL == db.URL {
		return errors.New("the destination is the database already in use")
	}
	dst, err := openStore(to)
	if err != nil {
		return err
	}
	defer dst.Close()
	if err := from.CopyTo(context.Background(), dst); err != nil {
		return err
	}
	if to.URL == "" {
		fmt.Println("Data copied to SQLite. Remove BLOBGATE_DATABASE_URL and restart Blobgate.")
		return nil
	}
	fmt.Println("Data copied to PostgreSQL. Set BLOBGATE_DATABASE_URL, keep the same master key and restart Blobgate.")
	return nil
}

func resetPassword(name string) error {
	st, _, err := openExisting()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	u, err := st.UserByName(ctx, name)
	if err != nil {
		return fmt.Errorf("user %q: %w", name, err)
	}
	pw := auth.RandomString()[:24]
	h, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	if err := st.SetPassword(ctx, u.ID, h); err != nil {
		return err
	}
	fmt.Printf("New password of %s: %s\n", u.Username, pw)
	return nil
}
