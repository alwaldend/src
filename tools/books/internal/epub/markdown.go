package epub

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

// render keeps Markdown parsing local to each section while sharing one XHTML document.
func render(ctx context.Context, sources fs.FS, paths []string, targets map[string]string) (string, error) {
	md := goldmark.New(
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithXHTML()),
	)
	var body strings.Builder
	for _, src := range paths {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("render %q: %w", src, err)
		}
		data, err := fs.ReadFile(sources, src)
		if err != nil {
			return "", fmt.Errorf("read section %q: %w", src, err)
		}
		if !utf8.Valid(data) {
			return "", fmt.Errorf("section %q is not UTF-8", src)
		}
		doc := md.Parser().Parse(text.NewReader(data))
		_, prefix, _ := strings.Cut(targets[src], "#")
		if err := rewrite(doc, src, prefix, targets); err != nil {
			return "", fmt.Errorf("resolve links in %q: %w", src, err)
		}
		fmt.Fprintf(&body, `<div id="%s">`, prefix)
		if err := md.Renderer().Render(&body, data, doc); err != nil {
			return "", fmt.Errorf("render section %q: %w", src, err)
		}
		body.WriteString("</div>\n")
	}
	return body.String(), nil
}

// rewrite scopes heading IDs to the source file and redirects local links to
// the matching section in this edition. It never opens a linked resource.
func rewrite(doc ast.Node, src, prefix string, targets map[string]string) error {
	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Heading:
			id, _ := n.AttributeString("id")
			n.SetAttributeString("id", []byte(fmt.Sprintf("%s.%s", prefix, id)))
		case *ast.Image:
			return ast.WalkStop, fmt.Errorf("embedded image %q is unsupported", n.Destination)
		case *ast.Link:
			u, err := url.Parse(string(n.Destination))
			if err != nil {
				return ast.WalkStop, fmt.Errorf("parse link %q: %w", n.Destination, err)
			}
			if u.IsAbs() || u.Host != "" {
				break
			}
			dest := src
			if u.Path != "" {
				dest = path.Join(path.Dir(src), u.Path)
			}
			href, ok := targets[dest]
			if !ok {
				return ast.WalkStop, fmt.Errorf("link %q is outside this edition", n.Destination)
			}
			if u.Fragment != "" {
				href += "." + u.EscapedFragment()
			}
			n.Destination = []byte(href)
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return fmt.Errorf("rewrite Markdown references: %w", err)
	}
	return nil
}
