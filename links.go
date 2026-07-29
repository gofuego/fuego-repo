package repotheme

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/gofuego/fuego/core"
	"github.com/gofuego/fuego/parsers/markdown"
)

var hrefRe = regexp.MustCompile(`href="([^"]+)"`)

// RewriteContentLinks (a BeforeRender hook) keeps a repository's own relative
// Markdown links working on the rendered site. A repo's Markdown is written for
// the GitHub view — "see [main.go](./main.go)" or "[the schema](db/schema.sql)"
// — so this hook resolves each relative href against the page's source location
// and, when the target file rendered as a page (Markdown or source), rewrites
// the href to that page's relative URL. Absolute URLs, anchors, mailto, and
// links to files that aren't pages (e.g. images the engine copied as assets)
// pass through untouched. This is what makes browsing the repo — and
// -strict-links — viable over an unmodified checkout.
func RewriteContentLinks(pages []*core.Page) ([]*core.Page, error) {
	// Source path → routed URL, for every rendered page.
	byRel := make(map[string]string, len(pages))
	for _, p := range pages {
		if p.Skip || p.RelPath == "" || strings.HasPrefix(p.RelPath, "_virtual/") {
			continue
		}
		byRel[p.RelPath] = p.URL
	}

	for _, p := range pages {
		if p.Skip || p.Type != markdown.Type {
			continue
		}
		dir := path.Dir(p.RelPath)
		for i := range p.Nodes {
			n := &p.Nodes[i]
			if !n.Raw || n.Content == "" {
				continue
			}
			n.Content = hrefRe.ReplaceAllStringFunc(n.Content, func(m string) string {
				href := m[len(`href="`) : len(m)-1]
				if strings.Contains(href, "://") || strings.HasPrefix(href, "/") ||
					strings.HasPrefix(href, "#") || strings.HasPrefix(href, "mailto:") {
					return m
				}
				target, fragment, _ := strings.Cut(href, "#")
				if target == "" {
					return m
				}
				rel := path.Clean(path.Join(dir, target))
				url, ok := byRel[rel]
				if !ok {
					return m
				}
				newHref := relativeURL(p.URL, url)
				if fragment != "" {
					newHref += "#" + fragment
				}
				return fmt.Sprintf("href=%q", newHref)
			})
		}
	}
	return pages, nil
}

// relativeURL computes the relative path from one site-absolute page URL to
// another (both directory-style, trailing slash), so a rewritten link resolves
// the same regardless of the site's base URL.
func relativeURL(from, to string) string {
	fromSegs := splitURL(from)
	toSegs := splitURL(to)
	common := 0
	for common < len(fromSegs) && common < len(toSegs) && fromSegs[common] == toSegs[common] {
		common++
	}
	rel := strings.Repeat("../", len(fromSegs)-common) + strings.Join(toSegs[common:], "/")
	if rel == "" {
		return "./"
	}
	if !strings.HasSuffix(rel, "/") {
		rel += "/"
	}
	return rel
}

func splitURL(u string) []string {
	u = strings.Trim(u, "/")
	if u == "" {
		return nil
	}
	return strings.Split(u, "/")
}
