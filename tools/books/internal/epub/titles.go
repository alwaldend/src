package epub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// ResolveManifest resolves chapter labels before the manifest is hashed or exported.
func ResolveManifest(ctx context.Context, sources fs.FS, draft []byte) ([]byte, error) {
	var b book
	if err := json.Unmarshal(draft, &b); err != nil {
		return nil, fmt.Errorf("decode draft: %w", err)
	}
	for i, c := range b.Chapters {
		title, err := c.resolveTitle(ctx, sources)
		if err != nil {
			return nil, fmt.Errorf("chapter %q: %w", c.Fallback, err)
		}
		b.Chapters[i].Title = title
		b.Chapters[i].Fallback = ""
	}
	// Preserve the Bazel JSON layout used for content-derived edition identifiers.
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetIndent("", "\t")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(b); err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return out.Bytes(), nil
}

// resolveTitle prioritizes explicit titles, then section metadata, headings and target names.
func (c chapter) resolveTitle(ctx context.Context, sources fs.FS) (string, error) {
	if title := strings.TrimSpace(c.Title); title != "" {
		return title, nil
	}
	var heading string
	for _, src := range c.Srcs {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("resolve %q: %w", src, err)
		}
		title, body, err := readSection(sources, src)
		if err != nil {
			return "", fmt.Errorf("read %q: %w", src, err)
		}
		if title != "" {
			return title, nil
		}
		if heading == "" {
			heading = firstHeading(body)
		}
	}
	if heading != "" {
		return heading, nil
	}
	return c.Fallback, nil
}

// readSection strips only delimited YAML at the beginning of a Markdown section.
func readSection(sources fs.FS, src string) (string, []byte, error) {
	data, err := fs.ReadFile(sources, src)
	if err != nil {
		return "", nil, fmt.Errorf("read section: %w", err)
	}
	if !utf8.Valid(data) {
		return "", nil, fmt.Errorf("section is not UTF-8")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	first, header, found := bytes.Cut(data, []byte("\n"))
	if !found || string(bytes.TrimRight(first, " \t\r")) != "---" {
		return "", data, nil
	}
	for rest := header; len(rest) > 0; {
		line, body, _ := bytes.Cut(rest, []byte("\n"))
		switch string(bytes.TrimRight(line, " \t\r")) {
		case "---", "...":
			var meta struct {
				// Title optionally supplies the navigation label.
				Title string `yaml:"title"`
			}
			if err := yaml.Unmarshal(header[:len(header)-len(rest)], &meta); err != nil {
				return "", nil, fmt.Errorf("decode YAML front matter: %w", err)
			}
			return strings.TrimSpace(meta.Title), body, nil
		}
		rest = body
	}
	// A standalone horizontal rule is valid Markdown.
	return "", data, nil
}

// firstHeading returns plain inline text from the first nonempty top-level H1.
func firstHeading(data []byte) string {
	doc := goldmark.DefaultParser().Parse(text.NewReader(data))
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		h, ok := node.(*ast.Heading)
		if !ok || h.Level != 1 {
			continue
		}
		var title strings.Builder
		_ = ast.Walk(h, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if entering {
				switch v := n.(type) {
				case *ast.Text:
					value := v.Value(data)
					if _, code := v.Parent().(*ast.CodeSpan); !code {
						value = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(value)))
					}
					title.Write(value)
					if v.SoftLineBreak() || v.HardLineBreak() {
						title.WriteByte(' ')
					}
				case *ast.String:
					title.Write(v.Value)
				}
			}
			return ast.WalkContinue, nil
		})
		if s := strings.TrimSpace(title.String()); s != "" {
			return s
		}
	}
	return ""
}
