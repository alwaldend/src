package epub

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"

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
		title, data, err := readSection(sources, src)
		if err != nil {
			return "", fmt.Errorf("render section %q: %w", src, err)
		}
		first, rest, ok := strings.Cut(strings.TrimLeft(string(data), "\n"), "\n\n")
		if ok && strings.HasPrefix(first, "# ") {
			heading := strings.TrimPrefix(first, "# ")
			if credit, prose, found := strings.Cut(rest, "\n\n"); found && legacyCredit.MatchString(credit) {
				data = []byte(first + "\n\n" + strings.TrimPrefix(prose, heading+"\n\n"))
			} else if title == heading {
				data = []byte(first + "\n\n" + ReaderBody(title, rest))
			}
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

// legacyCredit recognizes the old display link in TWKAN imports only.
var legacyCredit = regexp.MustCompile(`^\[[^\]]+ · [^\]]+\]\(https?://(?:www\.)?twkan\.com/txt/[0-9]+/[0-9]+\)$`)

// numericHeading limits removal to an exact numbered chapter label.
var numericHeading = regexp.MustCompile("^(?:Chapter [0-9]+|第[0-9]+章)$")

// ReaderBody removes an immediate plain-text echo of a numbered heading
// from reading copies, leaving archival Markdown and later mentions intact.
func ReaderBody(title, body string) string {
	if numericHeading.MatchString(title) {
		return strings.TrimPrefix(body, title+"\n\n")
	}
	return body
}
