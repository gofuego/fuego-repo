package repotheme

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/gofuego/fuego/core"
	"github.com/gofuego/fuego/parsers/markdown"
)

// EnrichLayouts (an AfterParse hook) assigns the layout and a display title to
// every page, since neither parser sets one: Markdown pages render as prose
// (layout "doc"), source files as a code page (layout "source"). Titles fall
// back to the file's base name because a parser cannot see the filename. All
// envelope values written here are JSON-shaped, so pages stay cache-eligible.
func EnrichLayouts(pages []*core.Page) ([]*core.Page, error) {
	for _, p := range pages {
		base := path.Base(p.RelPath)
		switch p.Type {
		case markdown.Type:
			// Snapshot the author's frontmatter before we inject our own keys,
			// so the doc page can surface it as a metadata panel. At this point
			// (AfterParse, before ROUTE) the envelope is exactly what the file
			// declared.
			fm := frontmatterEntries(p.Envelope)
			if p.Layout == "" {
				p.Layout = "doc"
			}
			if _, ok := p.Envelope["title"]; !ok {
				p.Envelope["title"] = strings.TrimSuffix(base, path.Ext(base))
			}
			if len(fm) > 0 {
				p.Envelope["frontmatter"] = fm
			}
		case SourceType:
			p.Layout = "source"
			p.Envelope["title"] = base
			// Route by the FULL filename, not the extension-stripped stem the
			// engine's filesystem mirror uses by default. A repo viewer renders
			// arbitrarily many files that share a stem — go.mod/go.sum both
			// stem to "go", and a dotfile like .gitignore stems to "" (which
			// would route to the directory root and collide with the README
			// home). The full name is unique per directory and reads like the
			// file itself.
			p.Envelope["slug"] = base
			if ext := strings.TrimPrefix(path.Ext(base), "."); ext != "" {
				p.Envelope["lang"] = ext
			}
		}
	}
	return pages, nil
}

// frontmatterEntries flattens a Markdown page's YAML frontmatter into an
// ordered, template-friendly list: common keys (title, summary, date, tags, …)
// first, then the rest alphabetically, so the metadata panel reads consistently
// across files. List values become chip lists; scalars become strings. All
// values stay JSON-shaped, so pages remain cache-eligible.
func frontmatterEntries(env core.Envelope) []any {
	rank := map[string]int{
		"title": 0, "summary": 1, "description": 2, "date": 3,
		"author": 4, "authors": 5, "status": 6, "tags": 7, "categories": 8,
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ri, oki := rank[keys[i]]
		rj, okj := rank[keys[j]]
		if !oki {
			ri = 100
		}
		if !okj {
			rj = 100
		}
		if ri != rj {
			return ri < rj
		}
		return keys[i] < keys[j]
	})

	out := make([]any, 0, len(keys))
	for _, k := range keys {
		entry := map[string]any{"key": k}
		switch v := env[k].(type) {
		case []any:
			list := make([]any, 0, len(v))
			for _, it := range v {
				list = append(list, fmt.Sprint(it))
			}
			entry["list"] = list
		case string:
			entry["value"] = v
		default:
			entry["value"] = fmt.Sprint(v)
		}
		out = append(out, entry)
	}
	return out
}

// HomeFromReadme (an Index hook, after ROUTE) makes the site's index page the
// repository's README — but never requires one. If a root README.md rendered
// as a page, its URL is moved to "/" and it renders through the home layout.
// If there is no README (or something already owns "/", e.g. a root index.md),
// a minimal virtual home is synthesized listing the top-level entries, so a
// README-less repo still produces a working landing page instead of breaking.
func HomeFromReadme(pages []*core.Page) ([]*core.Page, error) {
	var readme *core.Page
	rootTaken := false
	for _, p := range pages {
		if p.Skip {
			continue
		}
		if p.URL == "/" {
			rootTaken = true
		}
		if p.Type == markdown.Type && isRootReadme(p.RelPath) {
			readme = p
		}
	}

	if !rootTaken && readme != nil {
		readme.URL = "/"
		readme.Layout = "home"
		readme.Envelope["is_home"] = true
		return pages, nil
	}
	if rootTaken {
		return pages, nil
	}

	home := &core.Page{
		RelPath: "_virtual/home",
		Type:    "repo-home",
		URL:     "/",
		Layout:  "home",
		Envelope: core.Envelope{
			"title":     "Overview",
			"synthetic": true,
			"roots":     topLevelEntries(pages),
		},
	}
	return append(pages, home), nil
}

// topLevelEntries lists the repo's top-level directories and root files for the
// synthesized (README-less) home page. Directories are collapsed to one entry
// each; root-level files link to their page.
func topLevelEntries(pages []*core.Page) []any {
	dirs := map[string]bool{}
	var files []map[string]any
	for _, p := range pages {
		if p.Skip || p.URL == "" || strings.HasPrefix(p.RelPath, "_virtual/") {
			continue
		}
		seg, rest, cut := strings.Cut(p.RelPath, "/")
		if cut && rest != "" {
			dirs[seg] = true
			continue
		}
		files = append(files, map[string]any{"name": seg, "url": p.URL, "type": p.Type})
	}
	names := make([]string, 0, len(dirs))
	for d := range dirs {
		names = append(names, d)
	}
	sort.Strings(names)
	out := make([]any, 0, len(names)+len(files))
	for _, n := range names {
		out = append(out, map[string]any{"name": n + "/", "dir": true})
	}
	sort.Slice(files, func(i, j int) bool { return files[i]["name"].(string) < files[j]["name"].(string) })
	for _, f := range files {
		out = append(out, f)
	}
	return out
}

// BuildNavTree (a BeforeRender hook, registered last) assembles the repository
// file tree the sidebar renders on every page: directories nested as in the
// repo, one leaf per rendered page. Each leaf carries a "cat" of "doc"
// (Markdown) or "code" (everything else) so the sidebar's show-code toggle can
// hide code by default. The tree is built once and shared by reference on every
// envelope — JSON-shaped and read-only from the templates' side.
func BuildNavTree(pages []*core.Page) ([]*core.Page, error) {
	root := newNavDir("")
	for _, p := range pages {
		if p.Skip || p.URL == "" || strings.HasPrefix(p.RelPath, "_virtual/") {
			continue
		}
		cat := "code"
		if p.Type == markdown.Type {
			cat = "doc"
		}
		segs := strings.Split(p.RelPath, "/")
		dir := root
		for _, s := range segs[:len(segs)-1] {
			dir = dir.child(s)
		}
		dir.files = append(dir.files, map[string]any{
			"name": segs[len(segs)-1],
			"url":  p.URL,
			"cat":  cat,
		})
	}
	tree := root.toList()

	for _, p := range pages {
		if p.Skip {
			continue
		}
		p.Envelope["nav"] = tree
	}
	return pages, nil
}

type navDir struct {
	name  string
	dirs  map[string]*navDir
	files []map[string]any
}

func newNavDir(name string) *navDir {
	return &navDir{name: name, dirs: map[string]*navDir{}}
}

func (d *navDir) child(name string) *navDir {
	c, ok := d.dirs[name]
	if !ok {
		c = newNavDir(name)
		d.dirs[name] = c
	}
	return c
}

// toList renders a directory's entries in repo-browser order: directories
// first (alphabetical), then files (alphabetical).
func (d *navDir) toList() []any {
	names := make([]string, 0, len(d.dirs))
	for n := range d.dirs {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]any, 0, len(names)+len(d.files))
	for _, n := range names {
		out = append(out, map[string]any{
			"name":     n,
			"children": d.dirs[n].toList(),
		})
	}
	sort.Slice(d.files, func(i, j int) bool {
		return d.files[i]["name"].(string) < d.files[j]["name"].(string)
	})
	for _, f := range d.files {
		out = append(out, f)
	}
	return out
}

// isRootReadme reports whether relPath is a README.md at the repo root (the
// only README that becomes the site index). Case-insensitive on the stem to
// match README/readme, but anchored to the root so nested READMEs stay
// ordinary pages.
func isRootReadme(relPath string) bool {
	return !strings.Contains(relPath, "/") &&
		strings.EqualFold(relPath, "README.md")
}
