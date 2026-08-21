package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task147-cableguard/internal/clock"
	"task147-cableguard/internal/httpapi"
	"task147-cableguard/internal/selfcheck"
	"task147-cableguard/internal/service"
	"task147-cableguard/internal/store"
	"time"
)

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "error:", e)
		os.Exit(1)
	}
}
func run() error {
	addr := flag.String("addr", ":8080", "listen address")
	db := flag.String("db", "cableguard.db", "sqlite database")
	smoke := flag.Bool("smoke-test", false, "run self check")
	flag.Parse()
	if *smoke {
		out, e := selfcheck.Run(*db + ".smoke")
		if e != nil {
			return e
		}
		fmt.Println("smoke-test: ok", out)
		return nil
	}
	st, e := store.Open(*db)
	if e != nil {
		return e
	}
	defer st.Close()
	api := httpapi.New(service.New(st, clock.Real{}))
	srv := &http.Server{Addr: *addr, Handler: api, ReadHeaderTimeout: 5 * time.Second}
	errC := make(chan error, 1)
	go func() {
		log.Printf("cableguard listening on %s", *addr)
		if e := srv.ListenAndServe(); !errors.Is(e, http.ErrServerClosed) {
			errC <- e
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case e := <-errC:
		return e
	case <-sig:
		return srv.Close()
	}
}
