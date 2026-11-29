// Command control-room serves a live web dashboard for a SPIRE deployment.
//
// It reads agents and registration entries from the SPIRE server's admin API
// and serves them, along with the embedded web frontend, over HTTP.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ayushkothari27/spire-playground/internal/api"
	"github.com/ayushkothari27/spire-playground/internal/config"
	"github.com/ayushkothari27/spire-playground/internal/spire"
	"github.com/ayushkothari27/spire-playground/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("control room stopped", "err", err)
		os.Exit(1)
	}
}

// run wires everything together and blocks until the server stops.
func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client, err := spire.Dial(cfg.SpireServerSocket)
	if err != nil {
		return err
	}
	defer client.Close()

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           api.NewServer(client, cfg.RequestTimeout, web.Assets(), log).Handler(),
		ReadHeaderTimeout: 5 * time.Second, // limits slow-header attacks
	}

	// Stop cleanly on Ctrl+C or `docker stop` (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("control room listening", "addr", cfg.ListenAddr, "spireSocket", cfg.SpireServerSocket)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
