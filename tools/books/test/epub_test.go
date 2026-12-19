package books_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// artifact reads a declared output from the Bazel test runfiles.
func artifact(t *testing.T, name string) []byte {
	t.Helper()
	path, err := runfiles.Rlocation(os.Getenv(name))
	if err != nil {
		t.Fatalf("locate %s: %v", name, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return data
}

// document validates a complete XML member and checks fragments in reading order.
func document(t *testing.T, archive *zip.Reader, name string, fragments ...string) {
	t.Helper()
	data, err := fs.ReadFile(archive, name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	if err := xml.Unmarshal(data, new(struct{})); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	rest := string(data)
	for _, fragment := range fragments {
		_, after, ok := strings.Cut(rest, fragment)
		if !ok {
			t.Fatalf("%s missing or out of order %q in %s", name, fragment, data)
		}
		rest = after
	}
}

// TestEPUB checks two independent exports and follows the book's reading order.
func TestEPUB(t *testing.T) {
	data := artifact(t, "EPUB")
	if !bytes.Equal(data, artifact(t, "SECOND_COPY")) {
		t.Error("export changed with the output path")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) != 6 {
		t.Fatalf("got %d entries, want 6", len(archive.File))
	}
	first := archive.File[0]
	if first.Name != "mimetype" || first.Method != zip.Store || len(first.Extra) != 0 {
		t.Fatalf("invalid first entry: %+v", first.FileHeader)
	}
	if mime, err := fs.ReadFile(archive, "mimetype"); err != nil || string(mime) != "application/epub+zip" {
		t.Fatalf("invalid mimetype %q: %v", mime, err)
	}
	document(t, archive, "META-INF/container.xml", `full-path="EPUB/package.opf"`)
	document(t, archive, "EPUB/package.opf",
		`version="3.0"`, "urn:example:seasons", "Seasons &amp; Weather", "en-GB", "A. Writer",
		`property="dcterms:modified"`, `href="nav.xhtml"`, `properties="nav"`,
		`id="ch1"`, `href="ch1.xhtml"`, `id="ch2"`, `href="ch2.xhtml"`,
		"<spine>", `idref="ch1"`, `idref="ch2"`)
	document(t, archive, "EPUB/nav.xhtml", `epub:type="toc"`,
		`href="ch1.xhtml">Ice &amp; Snow</a>`, `href="ch2.xhtml">Autumn</a>`)
	document(t, archive, "EPUB/ch1.xhtml", `xmlns="http://www.w3.org/1999/xhtml"`,
		"<title>Ice &amp; Snow</title>", "First frost", "<strong>lake</strong>", "Thaw",
		`href="ch2.xhtml#part.1.leaves"`)
	document(t, archive, "EPUB/ch2.xhtml", `id="part.1.leaves"`, "café", "<code>a &lt; b</code>")
}

// TestTranslation checks that translated targets select their own title and text.
func TestTranslation(t *testing.T) {
	data := artifact(t, "FRENCH")
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	document(t, archive, "EPUB/package.opf", "Les saisons", "<dc:language>fr</dc:language>")
	document(t, archive, "EPUB/nav.xhtml", "Hiver", "Automne")
	document(t, archive, "EPUB/ch1.xhtml", `xml:lang="fr"`, "Le lac a gelé.")
	document(t, archive, "EPUB/ch2.xhtml", "Les feuilles tombent.")
}

// TestChapterTitles checks that the manifest and exported edition agree.
func TestChapterTitles(t *testing.T) {
	var manifest struct {
		// Chapters lists the resolved navigation titles in reading order.
		Chapters []struct {
			// Title is the resolved plain text.
			Title string
		}
	}
	if err := json.Unmarshal(artifact(t, "MANIFEST"), &manifest); err != nil {
		t.Fatal(err)
	}
	want := []string{"Neige & gel", "Automne", "fallback"}
	if len(manifest.Chapters) != len(want) {
		t.Fatalf("got %d chapters, want %d", len(manifest.Chapters), len(want))
	}
	for i, chapter := range manifest.Chapters {
		if chapter.Title != want[i] {
			t.Errorf("chapter %d title = %q, want %q", i, chapter.Title, want[i])
		}
	}
	data := artifact(t, "SHARED")
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	document(t, archive, "EPUB/nav.xhtml", "Neige &amp; gel", "Automne", "fallback")
	document(t, archive, "EPUB/ch1.xhtml", "<title>Neige &amp; gel</title>", "Hiver", "Le vent se lève.")
	page, err := fs.ReadFile(archive, "EPUB/ch1.xhtml")
	if err != nil || bytes.Contains(page, []byte("metadata-only")) {
		t.Fatalf("front matter leaked or chapter unreadable: %v", err)
	}
}
