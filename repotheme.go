// Package repotheme is the Fuego repo theme: point it at any repository and it
// renders every text file — Markdown as HTML, everything else as a
// line-numbered source page — as one navigable site that mirrors the repo's
// own folder structure. It is the generic, zero-config sibling of
// fuego-systheme: no fuego-formats dependency, no per-format opinions, just the
// engine's markdown parser plus one catch-all source parser.
//
// Register it on any Fuego engine with eng.Use(repotheme.Pack()), or point the
// fuego-repo CLI at a repository; nothing is written into the repo either way.
package repotheme

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"

	"github.com/gofuego/fuego/core"
	"github.com/gofuego/fuego/engine"
	"github.com/gofuego/fuego/parsers/markdown"
)

//go:embed all:theme
var themeFS embed.FS

//go:embed config-defaults.yaml
var configDefaults []byte

// Pack returns the repo theme format pack: the engine's markdown parser (for
// .md → HTML) plus the catch-all source parser (every other text file →
// line-numbered page), the theme, ignore defaults, and the hooks that default
// layouts, build the optional README home, rewrite in-repo links, and assemble
// the file-tree sidebar.
//
// The two parsers layer cleanly: source claims a curated set of text
// extensions and extensionless names, none of which is *.md, so Markdown falls
// through to the markdown parser's own extension claim. Anything neither
// claims (images, PDFs, unknown/binary files) stays an asset the engine copies
// verbatim — so README images render and files stay downloadable.
func Pack() core.Pack {
	theme, _ := fs.Sub(themeFS, "theme")
	return core.Pack{
		Name: "repotheme",
		Parsers: []core.Parser{
			markdown.Parser(),
			sourceParser(),
		},
		Theme:          theme,
		ConfigDefaults: configDefaults,
		Hooks: core.Hooks{
			AfterParse: []core.AfterParseHook{EnrichLayouts},
			Index:      []core.IndexHook{HomeFromReadme},
			// Order matters: rewrite in-repo links before the nav tree spans
			// every page. Both run BeforeRender so nothing they mutate reaches
			// the build cache (which stores post-PARSE state).
			BeforeRender: []core.BeforeRenderHook{RewriteContentLinks, BuildNavTree},
		},
	}
}

// Options configures a fuego-repo site build.
type Options struct {
	SiteName    string // site title (default: "Repository")
	BaseURL     string // base URL for the site (default: "")
	Output      string // output directory (default: "build")
	Command     string // "build", "serve", or "validate" (default: "serve")
	StrictLinks bool   // fail the build on a broken internal link
}

// Run builds (or serves) the repo site for a repository. Discovery runs over
// the repo itself — the parsers claim files by extension/name — and the pack
// supplies theme, config, and hooks, so nothing is written into the repository.
func Run(repoPath string, opts Options) error {
	applyOptionDefaults(&opts)

	eng := engine.New()
	eng.Use(Pack())

	bo := engine.BuildOptions{
		ContentDir:  repoPath,
		OutputDir:   opts.Output,
		SiteName:    opts.SiteName,
		BaseURL:     opts.BaseURL,
		StrictLinks: opts.StrictLinks,
	}

	ctx := context.Background()
	switch opts.Command {
	case "serve":
		// The dev server's incremental cache defaults to .fuego in the cwd;
		// keep the non-invasive promise by pointing it at a temp dir.
		cacheDir, err := os.MkdirTemp("", "fuego-repo-cache-*")
		if err != nil {
			return fmt.Errorf("creating cache dir: %w", err)
		}
		defer os.RemoveAll(cacheDir)
		bo.CacheDir = cacheDir
		return eng.Serve(ctx, bo)
	case "validate":
		n, err := eng.Validate(ctx, bo)
		if err != nil {
			return err
		}
		fmt.Printf("valid: %d pages\n", n)
		return nil
	case "build":
		return eng.Build(ctx, bo)
	default:
		return fmt.Errorf("unknown command %q (want build, serve, or validate)", opts.Command)
	}
}

func applyOptionDefaults(opts *Options) {
	if opts.SiteName == "" {
		opts.SiteName = "Repository"
	}
	if opts.Output == "" {
		opts.Output = "build"
	}
	if opts.Command == "" {
		opts.Command = "serve"
	}
}
