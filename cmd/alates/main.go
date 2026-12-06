package main

import (
	"log"
	"net/http"

	"alates/internal/auth"
	"alates/internal/config"
	"alates/internal/db"
	"alates/internal/handlers"
	"alates/internal/plugins"
)

func main() {
	cfg := config.Load()

	store, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer store.Close()

	secret := cfg.SecretKey
	if secret == "" {
		secret, err = store.EnsureSecret()
		if err != nil {
			log.Fatalf("failed to initialize session secret: %v", err)
		}
	}

	authMgr := auth.NewManager(secret)
	pluginReg := plugins.NewRegistry()

	srv, err := handlers.NewServer(cfg, store, authMgr, pluginReg)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	log.Printf("Alates CMS listening on http://localhost%s", cfg.Addr)
	log.Printf("Open /install (first run) or /al-admin in your browser")
	if err := http.ListenAndServe(cfg.Addr, srv.Routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
