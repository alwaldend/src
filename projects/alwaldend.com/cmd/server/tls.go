package main

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// enrollmentPath holds a one-time Vault ACME account binding on the data disk.
const enrollmentPath = "/data/acme-enrollment.json"

// serveTLS serves the site and renews its certificate on the persistent data disk.
func serveTLS(domain string, site http.Handler) error {
	var marker []byte
	var err error
	for attempt := 0; attempt < 20; attempt++ {
		marker, err = os.ReadFile("/data/website-acme-volume")
		if !errors.Is(err, os.ErrNotExist) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		return fmt.Errorf("verify persistent ACME volume: %w", err)
	}
	if string(marker) != "alwaldend.com ACME state\n" {
		return errors.New("unexpected persistent ACME volume marker")
	}
	binding, err := readEnrollment()
	if err != nil {
		return fmt.Errorf("load ACME enrollment: %w", err)
	}
	directory := os.Getenv("SITE_ACME_DIRECTORY")
	if directory == "" {
		return errors.New("SITE_ACME_DIRECTORY must name the ACME directory")
	}
	domains := []string{domain}
	if origin := os.Getenv("SITE_TLS_ORIGIN_DOMAIN"); origin != "" {
		domains = append(domains, origin)
	}
	if alias := os.Getenv("SITE_TLS_REDIRECT_DOMAIN"); alias != "" {
		domains = append(domains, alias)
		site = redirectSiteAlias(domain, alias, site)
	}
	manager := autocert.Manager{
		Prompt:                 autocert.AcceptTOS,
		HostPolicy:             autocert.HostWhitelist(domains...),
		Cache:                  autocert.DirCache("/data/acme"),
		Client:                 &acme.Client{DirectoryURL: directory},
		ExternalAccountBinding: binding,
	}
	tlsConfig := manager.TLSConfig()
	if binding != nil {
		tlsConfig.GetCertificate = func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			certificate, err := manager.GetCertificate(hello)
			if err == nil && !(len(hello.SupportedProtos) == 1 && hello.SupportedProtos[0] == acme.ALPNProto) {
				if err := os.Remove(enrollmentPath); err != nil && !errors.Is(err, os.ErrNotExist) {
					log.Print("Could not remove the consumed ACME enrollment from the private volume")
				}
			}
			return certificate, err
		}
	}
	server := http.Server{
		Addr:              ":443",
		Handler:           site,
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if os.Getenv("SITE_HTTP_REDIRECT") == "true" {
		listener, err := net.Listen("tcp", ":80")
		if err != nil {
			return fmt.Errorf("listen for HTTP redirects: %w", err)
		}
		redirects := http.Server{Handler: redirectHTTPS(domain), ReadHeaderTimeout: 10 * time.Second}
		defer redirects.Close()
		go func() {
			if err := redirects.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("HTTP redirect server stopped: %v", err)
			}
		}()
	}
	log.Printf("Listening on HTTPS port 443 for %s with persistent ACME storage", domain)
	if err := server.ListenAndServeTLS("", ""); err != nil {
		return fmt.Errorf("serve HTTPS for %q: %w", domain, err)
	}
	return nil
}

// redirectSiteAlias preserves the request path and query on the canonical HTTPS site.
func redirectSiteAlias(domain, alias string, site http.Handler) http.Handler {
	redirect := redirectHTTPS(domain)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if !strings.EqualFold(host, alias) {
			site.ServeHTTP(w, r)
			return
		}
		redirect.ServeHTTP(w, r)
	})
}

func redirectHTTPS(domain string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := url.URL{
			Scheme: "https", Host: domain, Path: r.URL.Path, RawPath: r.URL.RawPath,
			RawQuery: r.URL.RawQuery, ForceQuery: r.URL.ForceQuery,
		}
		http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
	})
}

// readEnrollment returns the one-time binding, if present, without logging its contents.
func readEnrollment() (*acme.ExternalAccountBinding, error) {
	data, err := os.ReadFile(enrollmentPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read enrollment file: %w", err)
	}
	var enrollment struct {
		// ID selects the external account binding at Vault.
		ID string `json:"id"`
		// Key is the base64url-encoded one-time HMAC key.
		Key string `json:"key"`
	}
	if err := json.Unmarshal(data, &enrollment); err != nil {
		return nil, errors.New("invalid ACME enrollment file")
	}
	key, err := base64.RawURLEncoding.DecodeString(enrollment.Key)
	if err != nil || len(key) == 0 || enrollment.ID == "" {
		return nil, errors.New("invalid ACME enrollment ID or HMAC key")
	}
	return &acme.ExternalAccountBinding{KID: enrollment.ID, Key: key}, nil
}
