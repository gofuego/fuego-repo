# fuego-repo

The **repo theme** for the [Fuego](https://github.com/gofuego/fuego)
meta-engine: point it at any repository and it renders every text file as one
navigable site that mirrors the repo's own folder structure. Markdown becomes
HTML; every other text file becomes a line-numbered source page (the way
GitHub shows a file). Nothing is written into the repository.

It is the generic, zero-config sibling of
[fuego-systheme](https://github.com/gofuego/fuego-systheme): where systheme
understands *specific* engineering artifacts (OpenAPI, DBML, Kubernetes, …)
through the fuego-formats parsers, fuego-repo has **no fuego-formats
dependency and no per-format opinions** — just the engine's Markdown parser
plus one catch-all source parser. It is the lowest-friction way to see Fuego
render something real.

## Use the CLI

```bash
go run github.com/gofuego/fuego-repo/cmd/fuego-repo@latest \
  -site-name "My Repo" /path/to/repo serve

# CI / deploy:
go run github.com/gofuego/fuego-repo/cmd/fuego-repo@latest \
  -site-name "My Repo" -base-url /my-repo -strict-links -output build . build
```

Install it onto your PATH instead:

```bash
go install github.com/gofuego/fuego-repo/cmd/fuego-repo@latest
fuego-repo -site-name "My Repo" /path/to/repo serve
```

Usage: `fuego-repo [flags] <repo-path> [build|serve|validate]` — the command
defaults to `serve`. Flags come **before** the repo path:
`-site-name`, `-base-url`, `-output`, `-strict-links`.

## What it renders

| File | Becomes |
|---|---|
| Markdown (`*.md`) | a prose page (GFM → HTML); in-repo relative links are rewritten to the target's rendered page |
| Any other text file (`*.go`, `*.ts`, `*.yaml`, `Dockerfile`, `Makefile`, `.gitignore`, …) | a line-numbered source page |
| Images, PDFs, and anything unrecognized | copied verbatim as a downloadable asset — so README images render and files stay linkable |

- **Left navigation** mirrors the folder tree, collapsed by default, with the
  path to the current file expanded.
- A **"Show code" toggle** (off by default) hides source pages from the nav so
  you see documentation first; flip it to browse code. Folders that contain no
  documentation collapse away with it. Code pages are always built and
  reachable by URL — the toggle only affects the tree.
- The **index is the repository's README**, rendered as the home page. There is
  no requirement for one: a repo without a root `README.md` gets a synthesized
  landing page listing its top-level entries, so the build never breaks.

## Use as a pack

```go
import repotheme "github.com/gofuego/fuego-repo"

eng := engine.New()
eng.Use(repotheme.Pack())
```

The pack carries the two parsers, the theme, an `ignore` list of non-content
trees (`.git`, `node_modules`, `build`, …), and the hooks that default
layouts, build the optional README home, rewrite in-repo links, and assemble
the file-tree sidebar. Your site's own config and `theme/` files override
anything the pack supplies.

The source parser claims a curated set of text extensions and extensionless
names (see `sourceGlobs` in `source.go`) — deliberately **not** `*.md` (the
markdown parser owns those) and not binary formats (they stay assets). Register
a parser yourself before the pack to claim differently named files;
user-registered parsers take precedence.

## Contributing

`develop` is the default branch; `main` is protected (PR-only). Run
`go test ./... -race` before merging. The theme's `style.css` is hand-written —
no CSS build step. Dependencies stay permissive (no GPL) — the open-core line.
