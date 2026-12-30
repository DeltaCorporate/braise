// Command braise-server runs the vault and its interface.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no time zone files

	"github.com/DeltaCorporate/braise/internal/auth"
	"github.com/DeltaCorporate/braise/internal/backup"
	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/config"
	"github.com/DeltaCorporate/braise/internal/core"
	"github.com/DeltaCorporate/braise/internal/pki"
	"github.com/DeltaCorporate/braise/internal/server"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
	"github.com/DeltaCorporate/braise/internal/webui"
)

const usage = `Usage: braise-server [command]

  serve                  run the server (default)
  keygen                 print a new master key
  backup FILE            write a checked copy of the database
  check FILE             check a backup with the current master key
  restore FILE           replace the database with a backup (stop the server first)
  rekey NEW_KEY_FILE     encrypt everything again with a new key (stop the server first)
  reset-account          forget the password and the second factor, keep the vault
                         (stop the server first)
  health                 ask the running server if it is alive
  version                print the version

Settings come from the environment, see
` + brand.Docs + `settings.html
`

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"serve"}
	}
	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, brand.Slug+"-server:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command, rest := args[0], args[1:]
	want := map[string]int{"backup": 1, "check": 1, "restore": 1, "rekey": 1}[command]
	if len(rest) != want {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("wrong arguments")
	}
	switch command {
	case "keygen":
		fmt.Println(vault.GenerateKey())
		return nil
	case "version":
		fmt.Println(brand.Version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "health":
		return health()
	case "serve", "backup", "check", "restore", "rekey", "reset-account":
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", command)
	}

	cfg, err := config.Load()
	if err != nil && command == "serve" {
		return err
	}
	key, err := vault.LoadKey(cfg.KeyFile)
	if err != nil {
		return err
	}
	path := store.DefaultPath(cfg.Data)
	if command == "serve" {
		return serve(cfg, key)
	}
	if command == "check" {
		if err := store.Check(rest[0], key); err != nil {
			return err
		}
		fmt.Println("The backup is intact and this key opens it.")
		return nil
	}
	if command == "backup" {
		// Safe next to a running server.
		db, err := store.Open(path, key)
		if err != nil {
			return err
		}
		defer db.Close()
		return db.Backup(context.Background(), rest[0])
	}

	unlock, err := lock(cfg.Data)
	if err != nil {
		return err
	}
	defer unlock()
	if command == "restore" {
		if err := store.Restore(rest[0], path, key); err != nil {
			return err
		}
		fmt.Println("Restored. The previous database is kept next to it, ending in .before-restore.")
		fmt.Println("Tokens revoked after this backup work again: revoke them once more.")
		return nil
	}
	db, err := store.Open(path, key)
	if err != nil {
		return err
	}
	defer db.Close()
	if command == "rekey" {
		next, err := vault.LoadKey(rest[0])
		if err != nil {
			return err
		}
		if err := db.Rekey(next); err != nil {
			return err
		}
		fmt.Println("Done. Start the server with the new key. Older backups still need the old one.")
		return nil
	}
	return auth.ResetAccount(db)
}

// lock keeps two processes from owning the same data directory.
func lock(dir string) (func(), error) {
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("data directory: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("the server is running on this data directory: stop it first")
	}
	return func() { f.Close() }, nil
}

// One connection per application and per open page, a few more while a page loads.
const (
	maxConnections = 300
	maxPerAddress  = 100
)

func serve(cfg *config.Server, key *vault.Vault) error {
	// Keeps the memory low after a password check, which needs 32 MB for a moment.
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(100 << 20)

	unlock, err := lock(cfg.Data)
	if err != nil {
		return err
	}
	defer unlock()
	db, err := store.Open(store.DefaultPath(cfg.Data), key)
	if err != nil {
		return err
	}
	defer db.Close()
	clk := clock.System()

	accounts, err := auth.New(db, clk)
	if err != nil {
		return err
	}
	hub := server.NewHub(clk)
	service := core.New(db, clk, hub)
	defer service.Close()
	backups, err := backup.New(db, clk, cfg.BackupDir)
	if err != nil {
		return err
	}
	defer backups.Close()

	web := server.Config{Hosts: cfg.Hosts, Networks: cfg.Networks, Proxy: cfg.Proxy, Files: webui.FS()}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}}
	switch {
	case cfg.PlainHTTP():
		tlsConfig = nil
	case cfg.CertFile != "":
		files := &certFiles{cert: cfg.CertFile, key: cfg.CertKey}
		if _, err := files.get(nil); err != nil {
			return fmt.Errorf("certificate: %w", err)
		}
		tlsConfig.GetCertificate = files.get
	default:
		authority, created, err := pki.Load(db, clk, cfg.Hosts)
		if err != nil {
			return fmt.Errorf("local authority: %w", err)
		}
		if created && !cfg.ProxyTLS {
			slog.Warn("new local authority: give /ca.pem to the launchers and to your browser", "hosts", cfg.Hosts)
		}
		if !cfg.ProxyTLS { // browsers and launchers see the certificate of the proxy
			web.CA = authority.PEM()
		}
		tlsConfig.GetCertificate = authority.GetCertificate
	}

	handler := server.New(web, accounts, service, backups, hub, clk)
	if err := service.Resume(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	perAddress := maxPerAddress
	if len(cfg.Proxy) > 0 {
		perAddress = 0
		// Nobody may skip the proxy, nor take a place.
		listener = &proxyOnly{Listener: listener, allowed: cfg.Proxy}
	}
	listener = server.LimitListener(listener, maxConnections, perAddress)
	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
	}
	httpServer := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0), // TLS handshake noise from scanners
	}
	slog.Info("ready", "version", brand.Version, "listen", listener.Addr().String(), "hosts", cfg.Hosts, "tls", tlsConfig != nil)
	if code := accounts.SetupCode(); code != "" {
		slog.Info("first launch: open the page and type this code", "code", code)
	}

	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	failed := make(chan error, 1)
	go func() { failed <- httpServer.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-stop.Done():
	}
	slog.Info("stopping")
	hub.Close()
	ctx, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	return httpServer.Shutdown(ctx)
}
