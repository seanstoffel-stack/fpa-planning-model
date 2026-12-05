package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"fpaplanning/internal/auth"
	"fpaplanning/internal/store"
	"fpaplanning/internal/web"
)

func main() {
	addr := ":" + env("PORT", "8741")
	dir := env("DATA_DIR", "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "plan.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	am, err := auth.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	app, err := web.New(st, am)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("combined plan listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, app.Handler()))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
