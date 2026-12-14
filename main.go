// Command pokemon-global-link is OpenPak's Pokemon Global Link: the GTS store, battle records and
// the Global Showcase usage rankings, with a legality gate on every Pokemon that enters.
package main

import (
	"context"
	emit "github.com/openpak/rewards-emit"
	"log"
	"net/http"
	"os"
	"time"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	listeners := newHTTPGroup()
	defer listeners.stop()
	key := os.Getenv("PGL_INTERNAL_KEY")
	if key == "" {
		log.Fatal("PGL_INTERNAL_KEY is required")
	}
	st, err := OpenStore(os.Getenv("PGL_DATABASE_URL"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	log.Printf("pokemon-global-link: using Postgres")
	api := &API{Store: st, Key: key, Check: &HTTPChecker{
		URL: env("PGL_LEGALITY_URL", "http://pokemon-legality:20170"), Key: os.Getenv("PGL_LEGALITY_KEY")},
		Rewards: emit.FromEnv("pokemon-global-link")}
	srv := &http.Server{Addr: env("PGL_HTTP_ADDR", ":20160"), Handler: api.Routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
	{ // account erasure (card #120): own listener, never published to the host
		es := &http.Server{Addr: env("ERASE_ADDR", ":9099"), Handler: api.EraseRoutes(), ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
		log.Printf("pokemon-global-link erase listener on %s", es.Addr)
		listeners.listen(es)
	}
	log.Printf("pokemon-global-link listening on %s", srv.Addr)
	listeners.listen(srv)
	listeners.wait()
	flush, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	api.Rewards.Close(flush)
}
