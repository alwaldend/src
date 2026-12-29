package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// appID restricts file names and Exec arguments to single Kubernetes DNS labels.
var appID = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

// iconID permits theme icons only, excluding paths and desktop entry escapes.
var iconID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

// titleKey selects the display name for GNOME.
const titleKey = "desktop.alwaldend.com/name"

// iconKey selects an icon installed in the session.
const iconKey = "desktop.alwaldend.com/icon"

// header distinguishes managed entries from files belonging to other applications.
const header = "[Desktop Entry]\nX-Kubernetes-Desktop=true\n"

// valid prevents metadata from supplying additional desktop fields or arguments.
func valid(app application) bool {
	title := app.Metadata.Annotations[titleKey]
	return appID.MatchString(app.Metadata.Name) && iconID.MatchString(app.Metadata.Annotations[iconKey]) &&
		strings.TrimSpace(title) != "" && !strings.ContainsAny(title, "\x00\n\r\\")
}

// reconcile replaces only changed entries and leaves unmanaged files alone.
func reconcile(dir string, apps map[string]application) error {
	pending := make(map[string]string, len(apps))
	for id, app := range apps {
		annotations := app.Metadata.Annotations
		pending[id+".desktop"] = fmt.Sprintf(header+"Type=Application\nName=%s\nIcon=%s\nExec=/usr/local/bin/catalog launch %s\n",
			annotations[titleKey], annotations[iconKey], id)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list desktop entries: %w", err)
	}
	for _, file := range files {
		name := file.Name()
		if !file.Type().IsRegular() || !strings.HasSuffix(name, ".desktop") {
			delete(pending, name)
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read launcher %q: %w", name, err)
		}
		if !strings.HasPrefix(string(data), header) || string(data) == pending[name] {
			delete(pending, name)
			continue
		}
		if _, ok := pending[name]; !ok {
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("retire launcher %q: %w", name, err)
			}
		}
	}
	for name, data := range pending {
		if err := publish(dir, name, data); err != nil {
			return fmt.Errorf("update launcher %q: %w", name, err)
		}
	}
	return nil
}

// publish atomically replaces a launcher so GNOME sees only complete files.
func publish(dir, name, data string) error {
	file, err := os.CreateTemp(dir, ".catalog-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(data)
	closeErr := file.Close()
	if err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("close temporary file: %w", closeErr)
	}
	if err := os.Rename(file.Name(), filepath.Join(dir, name)); err != nil {
		return fmt.Errorf("rename temporary file: %w", err)
	}
	return nil
}
