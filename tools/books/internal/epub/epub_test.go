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

// TestInferredTitles exercises Markdown structure and YAML independently of the exporter.
func TestInferredTitles(t *testing.T) {
	for input, want := range map[string]string{
		"---\r\ntitle: '雪: 第一章'\r\n---\r\n# Other":                                    "雪: 第一章",
		"---\ntitle: '   '\n---\n# Heading":                                           "Heading",
		"~~~\n# example\n~~~\n\n## Ignore\n\n# **Ice** &amp; [Snow](link)\n\n# Later": "Ice & Snow",
		"First\n=====\n":            "First",
		"---\n\n## Only a subtitle": "fallback",
		"# Use `&amp;` here":        "Use &amp; here",
		"# A \\*literal\\* star":    "A *literal* star",
	} {
		sources := fstest.MapFS{"chapter.md": {Data: []byte(input)}}
		c := chapter{Srcs: []string{"chapter.md"}, Fallback: "fallback"}
		got, err := c.resolveTitle(t.Context(), sources)
		if err != nil || got != want {
			t.Errorf("resolve %q = %q, %v, want %q", input, got, err, want)
		}
	}
}

// TestInvalidFrontMatter checks that a broken title identifies the source.
func TestInvalidFrontMatter(t *testing.T) {
	sources := fstest.MapFS{"chapter.md": {Data: []byte("---\ntitle: [broken\n---\n# Other")}}
	c := chapter{Srcs: []string{"chapter.md"}}
	if _, err := c.resolveTitle(t.Context(), sources); err == nil || !strings.Contains(err.Error(), "chapter.md") {
		t.Errorf("expected a chapter-specific YAML error, got %v", err)
	}
}

// TestVerify binds an archive to the order, language and text of its source files.
func TestVerify(t *testing.T) {
	sources := fstest.MapFS{"a.md": {Data: []byte("# One\n\nFirst.")}, "b.md": {Data: []byte("# One\n\nSecond.")}}
	var output bytes.Buffer
	data := []byte(`{"title":"Test","language":"en","chapters":[{"title":"One","srcs":["a.md"]},{"title":"One","srcs":["b.md"]}]}`)
	if err := Write(t.Context(), &output, sources, data, modified); err != nil {
		t.Fatal(err)
	}
	paths := []string{"a.md", "b.md"}
	if err := Verify(t.Context(), output.Bytes(), sources, paths, "en"); err != nil {
		t.Fatal(err)
	}
	if err := Verify(t.Context(), output.Bytes(), sources, paths, "fr"); err == nil {
		t.Fatal("accepted wrong language")
	}
	if err := Verify(t.Context(), output.Bytes(), sources, []string{"b.md", "a.md"}, "en"); err == nil {
		t.Fatal("accepted swapped duplicate headings")
	}
	sources["a.md"].Data = []byte("# One\n\nEdited.")
	if err := Verify(t.Context(), output.Bytes(), sources, paths, "en"); err == nil {
		t.Fatal("accepted stale contents")
	}
}

// TestRepeatedHeading keeps the heading and later prose while dropping the immediate numeric echo.
func TestRepeatedHeading(t *testing.T) {
	fs := fstest.MapFS{"a.md": {Data: []byte("---\ntitle: Chapter 32\n---\n\n# Chapter 32\n\nChapter 32\n\nBody\n\nChapter 32\n")}}
	got, err := render(t.Context(), fs, []string{"a.md"}, map[string]string{"a.md": "ch1.xhtml#s"})
	if err != nil || strings.Count(got, "Chapter 32") != 2 {
		t.Fatalf("%v %s", err, got)
	}
}

// TestLegacyHeading keeps the narrative while hiding imported boilerplate.
func TestLegacyHeading(t *testing.T) {
	fs := fstest.MapFS{"a.md": {Data: []byte("# 第64章\n\n[Title · Author](https://twkan.com/txt/1/2)\n\n第64章\n\nBody\n")}}
	got, err := render(t.Context(), fs, []string{"a.md"}, map[string]string{"a.md": "ch1.xhtml#s"})
	if err != nil || strings.Count(got, "第64章") != 1 || !strings.Contains(got, "Body") || strings.Contains(got, "twkan.com") {
		t.Fatalf("%v %s", err, got)
	}
}
