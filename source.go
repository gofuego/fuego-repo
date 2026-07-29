package repotheme

import (
	"html"
	"strings"

	"github.com/gofuego/fuego/core"
)

// SourceType is the page type for every non-Markdown text file. Markdown keeps
// the engine markdown parser's own type ("md"); everything the source parser
// claims is this.
const SourceType = "source"

// sourceNode is the single raw-HTML node the source parser emits: a
// line-numbered <pre>. It is raw, so the engine's default renderer passes it
// through untouched — no renderer template needed.
const sourceNode = "source-code"

// sourceGlobs is the catch-all claim set: a generous but curated list of
// text-file extensions and extensionless filenames. It deliberately excludes
// *.md (the markdown parser owns those) and every binary format — a file that
// matches none of these stays an asset the engine copies verbatim, so it is
// still downloadable and referenceable from a README.
//
// Patterns match base names only (dispatch is filename-scoped), and the
// longest matching pattern wins, so specific names like "go.mod" and
// "Dockerfile.*" coexist with broad extensions.
var sourceGlobs = []string{
	// Programming languages.
	"*.go", "*.ts", "*.tsx", "*.js", "*.jsx", "*.mjs", "*.cjs", "*.vue", "*.svelte",
	"*.py", "*.rb", "*.rs", "*.java", "*.kt", "*.kts", "*.scala", "*.groovy",
	"*.c", "*.h", "*.cc", "*.cpp", "*.cxx", "*.hpp", "*.hh", "*.cs", "*.fs",
	"*.php", "*.swift", "*.m", "*.mm", "*.dart", "*.lua", "*.pl", "*.pm",
	"*.r", "*.jl", "*.ex", "*.exs", "*.erl", "*.clj", "*.cljs", "*.hs", "*.ml",
	"*.sh", "*.bash", "*.zsh", "*.fish", "*.ps1", "*.bat", "*.cmd",
	"*.sql", "*.graphql", "*.gql", "*.proto", "*.thrift",
	"*.dbml", "*.mmd", "*.mermaid", "*.prisma",
	// Config, data, and markup.
	"*.yaml", "*.yml", "*.json", "*.jsonc", "*.json5", "*.toml", "*.ini",
	"*.cfg", "*.conf", "*.properties", "*.env", "*.xml", "*.html", "*.htm",
	"*.css", "*.scss", "*.sass", "*.less", "*.txt", "*.text", "*.rst",
	"*.tex", "*.csv", "*.tsv",
	// Build, tooling, and dotfiles.
	"*.mod", "*.sum", "*.work", "*.lock", "*.mk", "*.gradle", "*.cmake",
	"*.dockerfile", "*.tf", "*.tfvars", "*.hcl", "*.nix",
	"Dockerfile", "Dockerfile.*", "Containerfile", "Makefile", "Makefile.*",
	"CMakeLists.txt", "Rakefile", "Gemfile", "Gemfile.lock", "Procfile",
	"LICENSE", "NOTICE", "AUTHORS", "CODEOWNERS",
	".gitignore", ".gitattributes", ".dockerignore", ".editorconfig",
	".npmrc", ".nvmrc", ".prettierrc", ".eslintrc", ".babelrc",
	".env.*", "*.editorconfig",
}

// sourceParser is the catch-all parser: it produces one line-numbered raw-HTML
// node from any file it claims, carrying no envelope of its own (source files
// have no frontmatter). Line numbers come from a CSS counter, so nothing is
// baked into the copied text.
type srcParser struct{}

func sourceParser() core.Parser { return srcParser{} }

func (srcParser) Type() string { return SourceType }

func (srcParser) Filenames() []string {
	out := make([]string, len(sourceGlobs))
	copy(out, sourceGlobs)
	return out
}

func (srcParser) Parse(raw []byte) (core.Envelope, []core.Node, error) {
	return core.Envelope{}, []core.Node{{
		Type:    sourceNode,
		Content: renderCode(string(raw)),
		Raw:     true,
	}}, nil
}

// renderCode escapes the file and wraps each line in a <span class="cl"> inside
// a <pre class="code">. The line-number gutter is drawn by CSS
// (counter-increment on .cl), so copied text carries no numbers.
func renderCode(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.TrimSuffix(src, "\n")
	if src == "" {
		return `<pre class="code empty"><code><span class="cl"></span></code></pre>`
	}
	var b strings.Builder
	b.WriteString(`<pre class="code"><code>`)
	// Each line is a block-level span so the CSS line-number gutter aligns per
	// row; no literal newline between them (that would double the spacing —
	// block elements already break, and still copy-paste with newlines).
	for _, line := range strings.Split(src, "\n") {
		b.WriteString(`<span class="cl">`)
		b.WriteString(html.EscapeString(line))
		b.WriteString("</span>")
	}
	b.WriteString("</code></pre>")
	return b.String()
}
