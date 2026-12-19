package epub

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/fstest"
)

// manuscript describes a single chapter with two independently authored sections.
const manuscript = `{"title":"Example","language":"en","chapters":[{"title":"One","srcs":["a.md","b.md"]}]}`

// modified is the release timestamp supplied by the example publisher.
const modified = "2026-01-01T00:00:00Z"

// TestInvalidInput checks that unsupported resources cannot silently become broken links.
func TestInvalidInput(t *testing.T) {
	for input, want := range map[string]string{
		"![map](map.png)":    "image",
		"[next](missing.md)": "missing.md",
		"\xff":               "UTF-8",
	} {
		sources := fstest.MapFS{"a.md": {Data: []byte(input)}, "b.md": {}}
		err := Write(t.Context(), io.Discard, sources, []byte(manuscript), modified)
		if err == nil || !strings.Contains(err.Error(), "a.md") || !strings.Contains(err.Error(), want) {
			t.Errorf("export %q: got %v, want source path and %q", input, err, want)
		}
	}
}

// TestInvalidTimestamp rejects values that cannot represent the EPUB modification date.
func TestInvalidTimestamp(t *testing.T) {
	for _, stamp := range []string{"today", "2026-12-18T01:02:03.123Z", "2026-02-30T01:02:03Z"} {
		err := Write(t.Context(), io.Discard, fstest.MapFS{}, []byte(manuscript), stamp)
		if err == nil || !strings.Contains(err.Error(), stamp) {
			t.Errorf("invalid timestamp %q: %v", stamp, err)
		}
	}
}

// TestRepeatableExport checks the generated identifier and archive without an explicit ISBN.
func TestRepeatableExport(t *testing.T) {
	sources := fstest.MapFS{
		"a.md": {Data: []byte("# Start\n\n[Next](b.md)")},
		"b.md": {Data: []byte("# Start\n\n[External](https://example.org/)")},
	}
	var first, second bytes.Buffer
	for _, output := range []*bytes.Buffer{&first, &second} {
		if err := Write(t.Context(), output, sources, []byte(manuscript), modified); err != nil {
			t.Fatal(err)
		}
	}
	if first.Len() == 0 || !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("rebuilding changed the EPUB")
	}
}

// TestSectionLinks keeps repeated headings in different files independently addressable.
func TestSectionLinks(t *testing.T) {
	sources := fstest.MapFS{
		"a.md": {Data: []byte("# Start\n\n[Next](b.md#start)")},
		"b.md": {Data: []byte("# Start\n\n[Back](a.md)")},
	}
	targets := map[string]string{"a.md": "ch1.xhtml#part.1", "b.md": "ch1.xhtml#part.2"}
	body, err := render(t.Context(), sources, []string{"a.md", "b.md"}, targets)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`id="part.1.start"`, `id="part.2.start"`, `href="ch1.xhtml#part.2.start"`, `href="ch1.xhtml#part.1"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
}
