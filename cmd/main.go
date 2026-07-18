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
	"what-is-the-weather/config"
	"what-is-the-weather/handler"
	"what-is-the-weather/service"
)

func main() {
	// Get config
	cfg := config.GetConfig()

	// make dependencies
	weatherService := service.NewWeatherService(cfg)

	// declare handlers
	mux := http.NewServeMux()

	mux.Handle("/health", handler.HealthHandler())
	mux.Handle("/weather", handler.WeatherHandler(weatherService))

	server := &http.Server{
		Addr:         cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	run(server)
}

func run(srv *http.Server) {
	slog.Info("starting server")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverErr := make(chan error, 1)

	//start server in background thread
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		slog.Info("stopped serving new connections")
	}()

	select {
	case err := <-serverErr:
		slog.Error("server failed to start", "err", err)
		os.Exit(1)
	case <-time.After(100 * time.Millisecond):
		slog.Info("server started successfully")
	}

	shutdownCtx, sdCancel := context.WithTimeout(ctx, 10*time.Second)
	defer sdCancel()

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)
	<-sc

	slog.Info("received shutdown signal, initiating graceful shotdown")

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("error during graceful shutdown", "err", err)

		if err := srv.Close(); err != nil {
			slog.Error("error during forced shutdown", "err", err)
		}
	}

	slog.Info("server terminated")
}
