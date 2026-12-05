package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/pxc1984/digital-diary/backend/models/db"
	"github.com/pxc1984/digital-diary/backend/modules/setting"
	"github.com/pxc1984/digital-diary/backend/routers"
	"github.com/urfave/cli/v3"
)

func cmdWeb() *cli.Command {
	return &cli.Command{
		Name:  "web",
		Usage: "Start the HTTP server",
		Action: func(ctx context.Context, _ *cli.Command) error {
			if err := setting.Load(); err != nil {
				return err
			}
			if err := db.InitEngine(ctx); err != nil {
				return err
			}
			server := &http.Server{
				Addr:              setting.HTTPAddr(),
				Handler:           routers.NormalRoutes(),
				ReadHeaderTimeout: 10 * time.Second,
				IdleTimeout:       60 * time.Second,
			}
			errCh := make(chan error, 1)
			go func() {
				slog.Info("listening", "addr", server.Addr)
				errCh <- server.ListenAndServe()
			}()

			select {
			case err := <-errCh:
				return err
			case <-ctx.Done():
			}
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdownCtx); err != nil {
				return err
			}
			if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
}

func cmdMigrate() *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Apply database migrations and exit",
		Action: func(ctx context.Context, _ *cli.Command) error {
			if err := setting.Load(); err != nil {
				return err
			}
			return db.InitEngine(ctx)
		},
	}
}

func cmdHealthcheck() *cli.Command {
	return &cli.Command{
		Name:  "healthcheck",
		Usage: "Check the local HTTP health endpoint",
		Action: func(ctx context.Context, _ *cli.Command) error {
			if err := setting.Load(); err != nil {
				return err
			}
			host := setting.Host
			if host == "0.0.0.0" || host == "::" {
				host = "127.0.0.1"
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+":"+setting.Port+"/api/health", nil)
			if err != nil {
				return err
			}
			resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("health endpoint returned %s", resp.Status)
			}
			return nil
		},
	}
}
