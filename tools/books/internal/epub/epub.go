package epub

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"io/fs"
	"strings"
	"time"

	"golang.org/x/text/language"
)

// book matches the manifest produced by the book rule.
type book struct {
	// Author optionally supplies the EPUB creator.
	Author string `json:"author"`
	// Chapters preserves the declared reading order.
	Chapters []chapter `json:"chapters"`
	// Identifier optionally supplies a publisher-assigned ID.
	Identifier string `json:"identifier"`
	// Language applies to all content documents.
	Language string `json:"language"`
	// Title identifies the edition to readers.
	Title string `json:"title"`
}

// chapter collects the Markdown sections for a single spine entry.
type chapter struct {
	// Srcs lists execution-root-relative Markdown inputs in order.
	Srcs []string `json:"srcs"`
	// Title labels the chapter in navigation and the XHTML head.
	Title string `json:"title"`
	// Fallback holds the target name only while resolving a draft manifest.
	Fallback string `json:"fallback,omitempty"`
}

// container points readers to the package document inside the archive.
const container = `<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="EPUB/package.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`

// Write writes an EPUB using only the supplied manifest, sources and UTC timestamp.
func Write(ctx context.Context, output io.Writer, sources fs.FS, manifest []byte, modified string) error {
	var b book
	if err := json.Unmarshal(manifest, &b); err != nil {
		return fmt.Errorf("decode book: %w", err)
	}
	if _, err := language.Parse(b.Language); err != nil {
		return fmt.Errorf("parse language %q: %w", b.Language, err)
	}
	const timestamp = "2006-01-02T15:04:05Z"
	if len(modified) != len(timestamp) {
		return fmt.Errorf("expected a UTC modification time in whole seconds, got %q", modified)
	}
	if _, err := time.Parse(timestamp, modified); err != nil {
		return fmt.Errorf("parse modification time %q: %w", modified, err)
	}
	if b.Identifier == "" {
		b.Identifier = fmt.Sprintf("%x", sha256.Sum256(manifest))
	}

	archive := zip.NewWriter(output)
	if err := add(archive, "mimetype", "application/epub+zip"); err != nil {
		return fmt.Errorf("write EPUB signature: %w", err)
	}
	if err := add(archive, "META-INF/container.xml", container); err != nil {
		return fmt.Errorf("write container: %w", err)
	}

	var items, spine, links strings.Builder
	targets := make(map[string]string)
	for i, chapter := range b.Chapters {
		id := fmt.Sprintf("ch%d", i+1)
		fmt.Fprintf(&items, `<item id="%s" href="%s.xhtml" media-type="application/xhtml+xml"/>`, id, id)
		fmt.Fprintf(&spine, `<itemref idref="%s"/>`, id)
		fmt.Fprintf(&links, `<li><a href="%s.xhtml">%s</a></li>`, id, html.EscapeString(chapter.Title))
		for j, src := range chapter.Srcs {
			targets[src] = fmt.Sprintf("%s.xhtml#part.%d", id, j+1)
		}
	}

	opf := b.packageDocument(modified, items.String(), spine.String())
	if err := add(archive, "EPUB/package.opf", opf); err != nil {
		return fmt.Errorf("write package document: %w", err)
	}
	nav := `<nav epub:type="toc"><h1>` + html.EscapeString(b.Title) + `</h1><ol>` + links.String() + `</ol></nav>`
	if err := add(archive, "EPUB/nav.xhtml", b.xhtml(b.Title, nav)); err != nil {
		return fmt.Errorf("write navigation: %w", err)
	}
	for i, chapter := range b.Chapters {
		body, err := render(ctx, sources, chapter.Srcs, targets)
		if err != nil {
			return fmt.Errorf("render chapter %q: %w", chapter.Title, err)
		}
		if err := add(archive, fmt.Sprintf("EPUB/ch%d.xhtml", i+1), b.xhtml(chapter.Title, body)); err != nil {
			return fmt.Errorf("write chapter %q: %w", chapter.Title, err)
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish EPUB: %w", err)
	}
	return nil
}

// packageDocument lists publication metadata, resources and reading order.
func (b book) packageDocument(modified, items, spine string) string {
	creator := ""
	if b.Author != "" {
		creator = "<dc:creator>" + html.EscapeString(b.Author) + "</dc:creator>"
	}
	return fmt.Sprintf(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:identifier id="uid">%s</dc:identifier>
<dc:title>%s</dc:title>
<dc:language>%s</dc:language>
%s
<meta property="dcterms:modified">%s</meta>
</metadata>
<manifest>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
%s
</manifest>
<spine>%s</spine>
</package>`, html.EscapeString(b.Identifier), html.EscapeString(b.Title), html.EscapeString(b.Language),
		creator, modified, items, spine)
}

// xhtml wraps rendered content in an EPUB content document.
func (b book) xhtml(title, body string) string {
	return fmt.Sprintf(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="%s">
<head><title>%s</title></head>
<body>%s</body>
</html>`, html.EscapeString(b.Language), html.EscapeString(title), body)
}

// add keeps the first entry uncompressed and checks all XML before packaging.
func add(archive *zip.Writer, name, content string) error {
	header := &zip.FileHeader{Name: name, Method: zip.Store, ModifiedDate: 33} // DOS date 1980-01-01, no extra fields.
	if name != "mimetype" {
		header.Method = zip.Deflate
		if err := xml.Unmarshal([]byte(content), new(struct{})); err != nil {
			return fmt.Errorf("invalid XML in %q: %w", name, err)
		}
	}
	entry, err := archive.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("create entry %q: %w", name, err)
	}
	if _, err := io.WriteString(entry, content); err != nil {
		return fmt.Errorf("write entry %q: %w", name, err)
	}
	return nil
}
