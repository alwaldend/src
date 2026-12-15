package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

// main waits for private configuration before opening either public port.
func main() {
	log.Print("static-site: loading config.json")
	store := newStorage("http://169.254.169.254", "https://storage.yandexcloud.net")
	for {
		handler, err := store.loadSites(context.Background())
		if err == nil {
			log.Print("static-site: configuration loaded")
			serve(store, handler)
			return
		}
		log.Printf("static-site: configuration unavailable (%s), retrying", storageDiagnostic(err))
		time.Sleep(10 * time.Second)
	}
}

// serve enables ACME challenges, canonical HTTPS redirects and static files only.
func serve(store *storage, handler sites) {
	for _, site := range handler {
		if site.redirect == "" {
			go site.watch(context.Background(), 15*time.Second)
		}
	}
	plain, secure := newServers(store, handler)
	go func() {
		if err := plain.ListenAndServe(); err != nil {
			log.Fatal("HTTP listener stopped")
		}
	}()
	if err := secure.ListenAndServeTLS("", ""); err != nil {
		log.Fatal("HTTPS listener stopped")
	}
}

// newServers applies the hostname allowlist before looking up cached certificates.
func newServers(store *storage, handler sites) (*http.Server, *http.Server) {
	manager := &autocert.Manager{Prompt: autocert.AcceptTOS, HostPolicy: handler.allowHost, Cache: store}
	plain := &http.Server{
		Addr:              ":80",
		Handler:           manager.HTTPHandler(handler),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	secure := &http.Server{
		Addr:              ":443",
		Handler:           handler,
		TLSConfig:         manager.TLSConfig(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	secure.TLSConfig.GetCertificate = func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if err := handler.allowHost(hello.Context(), strings.ToLower(hello.ServerName)); err != nil {
			return nil, err
		}
		return manager.GetCertificate(hello)
	}
	return plain, secure
}
