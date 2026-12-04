package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	site "git.alwaldend.com/alwaldend/src/projects/alwaldend.com"
)

func run() error {
	siteFs, err := New(site.Site)
	if err != nil {
		return fmt.Errorf("could not create fs: %w", err)
	}
	siteFsSub, err := fs.Sub(siteFs, "site.dest")
	if err != nil {
		return fmt.Errorf("could not get site fs subtree: %w", err)
	}
	if _, err := fs.Stat(siteFsSub, "index.html"); err != nil {
		return fmt.Errorf("could not open embedded site homepage: %w", err)
	}
	fileServer := http.FileServer(http.FS(siteFsSub))
	if domain := os.Getenv("SITE_TLS_DOMAIN"); domain != "" {
		return serveTLS(domain, fileServer)
	}
	log.Println("Listening on 8080")
	if err := http.ListenAndServe("0.0.0.0:8080", fileServer); err != nil {
		return fmt.Errorf("could not listen and serve: %w", err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Printf("Error: %s", err)
		os.Exit(1)
	}
}
