package repotheme

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofuego/fuego/engine"
)

// buildFixture renders a testdata repo to a temp dir with strict link checking
// and returns the output directory. A strict build that fails here means the
// theme produced a broken internal link over an unmodified repo.
func buildFixture(t *testing.T, repo string) string {
	t.Helper()
	out := t.TempDir()
	eng := engine.New()
	eng.Use(Pack())
	err := eng.Build(context.Background(), engine.BuildOptions{
		ContentDir:  filepath.Join("testdata", repo),
		OutputDir:   out,
		SiteName:    "Demo",
		StrictLinks: true,
	})
	if err != nil {
		t.Fatalf("build %s: %v", repo, err)
	}
	return out
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

func mustExist(t *testing.T, dir, rel string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
		t.Fatalf("expected %s in output: %v", rel, err)
	}
}

func TestFixtureBuildsWithStrictLinks(t *testing.T) {
	out := buildFixture(t, "fixture")

	// README is the site index, rendered as HTML.
	home := read(t, out, "index.html")
	if !strings.Contains(home, "Demo Repo") {
		t.Error("index.html should render the README heading")
	}

	// The README's relative link to main.go is rewritten to that page's URL —
	// which keeps the full filename, so files sharing a stem don't collide.
	if !strings.Contains(home, `href="main.go/"`) {
		t.Errorf("README link to main.go should be rewritten to href=\"main.go/\"; got:\n%s", home)
	}

	// Every rendered page exists; source URLs keep the full filename.
	mustExist(t, out, "main.go/index.html")
	mustExist(t, out, "docs/guide/index.html") // markdown keeps the pretty stem
	mustExist(t, out, "internal/helper.go/index.html")
	mustExist(t, out, "Dockerfile/index.html")
	mustExist(t, out, "config.yaml/index.html")

	// Source pages are line-numbered code, escaped.
	src := read(t, out, "main.go/index.html")
	if !strings.Contains(src, `class="code"`) || !strings.Contains(src, `class="cl"`) {
		t.Error("main.go page should render as a line-numbered code block")
	}
	if !strings.Contains(src, "package main") {
		t.Error("main.go source text should appear on its page")
	}

	// Source pages carry the code category in the nav; docs carry doc.
	if !strings.Contains(src, "cat-code") || !strings.Contains(src, "cat-doc") {
		t.Error("sidebar should tag leaves with cat-code / cat-doc for the toggle")
	}

	// Files that share a stem, and dotfiles, each get a distinct page instead
	// of colliding at the directory root (the regression that once merged
	// .gitignore into the README home). Home stays a single clean document.
	mustExist(t, out, "go.mod/index.html")
	mustExist(t, out, "go.sum/index.html")
	mustExist(t, out, ".gitignore/index.html")
	if n := strings.Count(home, "</html>"); n != 1 {
		t.Errorf("home should be one HTML document, found %d </html>", n)
	}

	// A doc page surfaces its Markdown frontmatter as a metadata panel, with
	// list values rendered as chips.
	guide := read(t, out, "docs/guide/index.html")
	if !strings.Contains(guide, `class="frontmatter"`) {
		t.Error("doc page with frontmatter should render a metadata panel")
	}
	if !strings.Contains(guide, "onboarding") || !strings.Contains(guide, `class="fm-chip"`) {
		t.Error("frontmatter list values should render as chips")
	}

	// The binary asset is copied verbatim, not rendered as a page.
	mustExist(t, out, "assets/logo.png")
	if _, err := os.Stat(filepath.Join(out, "assets", "logo.png", "index.html")); err == nil {
		t.Error("logo.png should be a copied asset, not a rendered page")
	}
}

func TestFixtureWithoutReadmeSynthesizesHome(t *testing.T) {
	out := buildFixture(t, "noreadme")

	home := read(t, out, "index.html")
	if !strings.Contains(home, "No README") {
		t.Error("a repo without a README should still produce a working home page")
	}
	// Ordinary pages still render.
	mustExist(t, out, "main.go/index.html")
	mustExist(t, out, "notes.txt/index.html")
}
