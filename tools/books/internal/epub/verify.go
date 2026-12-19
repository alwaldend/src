package epub

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io/fs"
)

// Verify checks a book-generated single-file-per-entry EPUB against the
// ordered Markdown supplied by the translation workflow, including repeated titles.
func Verify(ctx context.Context, data []byte, sources fs.FS, paths []string, language string) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open EPUB: %w", err)
	}
	if len(z.File) != len(paths)+4 {
		return fmt.Errorf("unexpected EPUB file count for %d entries", len(paths))
	}
	mime, err := fs.ReadFile(z, "mimetype")
	if err != nil {
		return fmt.Errorf("read EPUB signature: %w", err)
	}
	if string(mime) != "application/epub+zip" || z.File[0].Name != "mimetype" || z.File[0].Method != zip.Store {
		return fmt.Errorf("invalid EPUB signature")
	}
	containerData, err := fs.ReadFile(z, "META-INF/container.xml")
	if err != nil {
		return fmt.Errorf("read container: %w", err)
	}
	if string(containerData) != container {
		return fmt.Errorf("unexpected EPUB container")
	}
	var pkg struct {
		// Language declares the edition language.
		Language string `xml:"metadata>language"`
		// Items maps package IDs to resource paths.
		Items []struct {
			// ID is the resource identifier.
			ID string `xml:"id,attr"`
			// Href is the path relative to the package.
			Href string `xml:"href,attr"`
		} `xml:"manifest>item"`
		// Spine orders references to the reading documents.
		Spine []struct {
			// Ref selects a resource by ID.
			Ref string `xml:"idref,attr"`
		} `xml:"spine>itemref"`
	}
	var nav struct {
		// Links are the ordered chapter links in the table of contents.
		Links []struct {
			// Href points to a chapter document.
			Href string `xml:"href,attr"`
			// Title is the displayed navigation label.
			Title string `xml:",chardata"`
		} `xml:"body>nav>ol>li>a"`
	}
	for name, dst := range map[string]any{"EPUB/package.opf": &pkg, "EPUB/nav.xhtml": &nav} {
		raw, err := fs.ReadFile(z, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if err := xml.Unmarshal(raw, dst); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
	}
	if pkg.Language != language || len(pkg.Spine) != len(paths) || len(nav.Links) != len(paths) || len(pkg.Items) != len(paths)+1 {
		return fmt.Errorf("expected %d chapters in %s, check language, manifest, spine and navigation", len(paths), language)
	}
	items := map[string]string{}
	for _, item := range pkg.Items {
		items[item.ID] = item.Href
	}
	if items["nav"] != "nav.xhtml" {
		return fmt.Errorf("missing navigation resource")
	}
	targets := map[string]string{}
	for i, path := range paths {
		targets[path] = fmt.Sprintf("ch%d.xhtml#part.1", i+1)
	}
	edition := book{Language: language}
	for i, path := range paths {
		name := fmt.Sprintf("ch%d.xhtml", i+1)
		c := chapter{Srcs: []string{path}}
		title, err := c.resolveTitle(ctx, sources)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", path, err)
		}
		if title == "" || items[pkg.Spine[i].Ref] != name || nav.Links[i].Href != name || nav.Links[i].Title != title {
			return fmt.Errorf("unexpected navigation or spine at %s", path)
		}
		body, err := render(ctx, sources, c.Srcs, targets)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		actual, err := fs.ReadFile(z, "EPUB/"+name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if string(actual) != edition.xhtml(title, body) {
			return fmt.Errorf("rendered chapter differs from %s", path)
		}
	}
	return nil
}
