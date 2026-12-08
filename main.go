package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const adminID int64 = 6986536422

func main() {
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		var key [32]byte
		if _, err := rand.Read(key[:]); err != nil {
			log.Fatal("could not generate webhook secret")
		}
		secret = hex.EncodeToString(key[:])
	}
	origin, err := publicOrigin(os.Getenv("PUBLIC_URL"))
	if err != nil {
		log.Fatal(err)
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	b := bot{admin: adminID, secret: secret, publicURL: origin, path: filepath.Join(dir, "state.json"), state: state{Locked: true, Approved: map[int64]int64{}}}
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
	mountChecker(mux)
	server := http.Server{Addr: ":" + port, Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	if err := configureWebhook(os.Getenv("BOT_TOKEN"), origin, secret); err != nil {
		log.Fatal(err)
	}
	log.Fatal(server.ListenAndServe())
}
