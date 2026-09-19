package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

const version = "1.0.1"

type config struct {
	port      int
	env       string
	debugMode bool
}

type application struct {
	config config
	log    *slog.Logger
}

func main() {
	var cfg config

	flag.IntVar(&cfg.port, "port", 4000, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Enviroment (development|staging|production)")
	flag.BoolVar(&cfg.debugMode, "debug", false, "Enable debug mode")
	flag.Parse()

	baseHandler := slog.NewJSONHandler(os.Stdout, nil)
	traceHandler := NewTraceHandler(baseHandler)

	logger := slog.New(traceHandler)

	app := &application{
		config: cfg,
		log:    logger,
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("Starting server", "port", server.Addr, "env", cfg.env)

	if err := server.ListenAndServe(); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
