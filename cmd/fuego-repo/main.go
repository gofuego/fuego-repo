package main

import (
	"flag"
	"fmt"
	"os"

	repotheme "github.com/gofuego/fuego-repo"
)

func main() {
	fs := flag.NewFlagSet("fuego-repo", flag.ContinueOnError)
	siteName := fs.String("site-name", "", "site title (default: \"Repository\")")
	baseURL := fs.String("base-url", "", "base URL for the generated site")
	output := fs.String("output", "", "output directory (default: \"build\")")
	strictLinks := fs.Bool("strict-links", false, "fail the build on a broken internal link")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: fuego-repo [flags] <repo-path> [build|serve|validate]")
		fmt.Fprintln(os.Stderr, "\nRenders every text file in a repository as one navigable site.")
		fmt.Fprintln(os.Stderr, "Nothing is written into the repository.")
		fmt.Fprintln(os.Stderr, "\nFlags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(1)
	}

	args := fs.Args()
	if len(args) < 1 {
		fs.Usage()
		os.Exit(1)
	}

	repoPath := args[0]
	command := "serve"
	if len(args) > 1 {
		command = args[1]
	}

	err := repotheme.Run(repoPath, repotheme.Options{
		SiteName:    *siteName,
		BaseURL:     *baseURL,
		Output:      *output,
		Command:     command,
		StrictLinks: *strictLinks,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fuego-repo: %v\n", err)
		os.Exit(1)
	}
}
