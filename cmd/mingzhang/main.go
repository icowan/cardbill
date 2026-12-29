package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/icowan/cardbill/internal/mingzhang/app"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/spf13/cobra"
)

func main() {
	if err := root().Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func root() *cobra.Command {
	cmd := &cobra.Command{Use: "mingzhang", SilenceUsage: true}
	cmd.AddCommand(serveCommand(), migrateCommand())
	return cmd
}
func serveCommand() *cobra.Command {
	var migrate bool
	c := &cobra.Command{Use: "serve", RunE: func(*cobra.Command, []string) error {
		cfg, err := config.LoadMingzhang()
		if err != nil {
			return err
		}
		application, err := app.New(context.Background(), cfg, migrate)
		if err != nil {
			return err
		}
		server := &http.Server{Addr: cfg.HTTPAddr, Handler: application.Handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
		errCh := make(chan error, 1)
		go func() { errCh <- server.ListenAndServe() }()
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(signals)
		var serveErr error
		select {
		case err := <-errCh:
			if !errors.Is(err, http.ErrServerClosed) {
				serveErr = err
			}
		case <-signals:
		}
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		shutdownErr := server.Shutdown(ctx)
		closeErr := application.Close(ctx)
		return errors.Join(serveErr, shutdownErr, closeErr)
	}}
	c.Flags().BoolVar(&migrate, "migrate", false, "apply core migrations before serving in non-production environments")
	return c
}
func migrateCommand() *cobra.Command {
	return &cobra.Command{Use: "migrate [core|vector] [up|down|status]", Args: cobra.ExactArgs(2), RunE: func(_ *cobra.Command, args []string) error {
		if args[0] != "core" && args[0] != "vector" {
			return fmt.Errorf("migration group must be core or vector")
		}
		cfg, err := config.LoadMingzhang()
		if err != nil {
			return err
		}
		db, err := database.Open(context.Background(), cfg.Database)
		if err != nil {
			return err
		}
		defer db.SQLCloser()
		if args[0] == "vector" {
			return db.MigrateVector(context.Background(), args[1])
		}
		return db.Migrate(context.Background(), args[1])
	}}
}
