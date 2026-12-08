package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	admin, err := strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)
	secret := os.Getenv("WEBHOOK_SECRET")
	if err != nil || admin <= 0 || len(secret) < 16 {
		log.Fatal("Set ADMIN_ID and a WEBHOOK_SECRET of at least 16 characters")
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	b := bot{admin: admin, secret: secret, path: filepath.Join(dir, "state.json"), state: state{Locked: true, Approved: map[int64]int64{}}}
	data, err := os.ReadFile(b.path)
	if err == nil {
		if err = json.Unmarshal(data, &b.state); err != nil {
			log.Fatal(err)
		}
	} else if !os.IsNotExist(err) {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("POST /telegram", b.webhook)
	server := http.Server{Addr: ":" + port, Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	if err := configureWebhook(secret); err != nil {
		log.Fatal(err)
	}
	log.Fatal(server.ListenAndServe())
}
