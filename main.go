package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amritraaz909/url-shortener-linkanalytics/config"
	"github.com/amritraaz909/url-shortener-linkanalytics/constants"
	"github.com/amritraaz909/url-shortener-linkanalytics/core"
	"github.com/amritraaz909/url-shortener-linkanalytics/db"
	"github.com/amritraaz909/url-shortener-linkanalytics/webserver"
	"github.com/amritraaz909/url-shortener-linkanalytics/webserver/handlers"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbStore, err := db.NewDb(ctx, cfg.Database.DSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer dbStore.(*db.DbParams).Close()

	coreOps := core.NewCore(dbStore)
	urlHandler := handlers.NewURLHandler(coreOps, cfg.Server.BaseURL)
	server := webserver.New(cfg.Server.Addr, urlHandler)

	go func() {
		log.Printf("listening on %s", cfg.Server.Addr)
		if err := server.Run(); err != nil {
			log.Fatalf("webserver: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), constants.ShutdownTimeout*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("webserver shutdown: %v", err)
	}
}
