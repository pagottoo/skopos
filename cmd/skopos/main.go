// Command skopos is a web console for Talos Linux.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/pagottoo/skopos/internal/api"
	"github.com/pagottoo/skopos/internal/talos"
	"github.com/pagottoo/skopos/internal/talos/fake"
	"github.com/pagottoo/skopos/internal/talos/live"
	"github.com/pagottoo/skopos/web"
)

// version is replaced at release time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "skopos:", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", "127.0.0.1:8080", "address to listen on")
	allowedHosts := flag.String("allowed-hosts", "",
		"comma-separated Host values to accept in addition to the listen address, written as the browser "+
			"sends them: with the port unless it is 80 or 443, e.g. skopos.example.com:8080")
	demo := flag.Bool("demo", false, "serve built-in demo data instead of a real cluster")
	talosconfig := flag.String("talosconfig", "",
		"path to the talosconfig; defaults to $TALOSCONFIG, then ~/.talos/config")
	contextName := flag.String("context", "", "talosconfig context to open first; defaults to the file's current context")
	flag.Parse()

	var reader talos.Reader = fake.New()
	if !*demo {
		path, err := live.ResolveConfigPath(*talosconfig)
		if err != nil {
			return err
		}
		r, err := live.New(path, *contextName)
		if err != nil {
			return err
		}
		defer r.Close()
		reader = r
		slog.Info("using talosconfig", "path", path)
		for _, name := range r.SkippedContexts() {
			slog.Warn("context left out: it uses Omni (SideroV1) authentication, which Skopos does not support yet", "context", name)
		}
	}

	// A real cluster is only served to whoever holds the launch token, which
	// is printed below. Demo data needs no protection.
	token := ""
	if !*demo {
		var err error
		if token, err = api.NewToken(); err != nil {
			return fmt.Errorf("generate access token: %w", err)
		}
	}

	// Bind before logging, so "listening" is only printed when it is true.
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	defer ln.Close() // for the early returns; Serve closes it too
	// Skopos has no login yet, so a real cluster is served on this machine
	// only. The check is on the address actually bound, not on the flag's
	// text: a name such as "localhost" can be made to resolve elsewhere.
	if tcp, ok := ln.Addr().(*net.TCPAddr); !*demo && (!ok || !tcp.IP.IsLoopback()) {
		return fmt.Errorf("refusing to serve a real cluster on %s: Skopos has no login yet, so anyone who can "+
			"reach that address could read the cluster. Listen on 127.0.0.1, or use --demo", ln.Addr())
	}

	// From the bound address too: it is the one in the URL printed below,
	// which the flag's text does not always match (port 0, for one).
	hosts, err := api.AllowedHosts(ln.Addr().String(), strings.Split(*allowedHosts, ","))
	if err != nil {
		return err
	}
	ui, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}

	handler := api.New(api.Config{
		Reader:       reader,
		Resolver:     api.LocalResolver,
		AllowedHosts: hosts,
		UI:           ui,
		Timeout:      10 * time.Second,
		Demo:         *demo,
		Version:      version,
		Token:        token,
	})

	// Cancelling ctx ends open log streams, so shutdown is not held up by them.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	slog.Info("skopos listening", "address", ln.Addr().String(), "demo", *demo)
	// The URL with the token goes to standard output only, not to the log:
	// it is a credential for this run.
	url := "http://" + ln.Addr().String() + "/"
	if token != "" {
		url += "?token=" + token
	}
	fmt.Printf("\nSkopos is ready. Open:\n\n  %s\n\n", url)
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	// Serve returns as soon as Shutdown starts; wait for in-flight requests.
	<-drained
	return nil
}
