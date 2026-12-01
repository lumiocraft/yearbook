// Lumio GitWrapped: a "year in code" card from your local git history. Offline, no upload.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lumiocraft/lumio-gitwrapped/internal/wrapped"
)

var version = "1.1.1"

func main() {
	var (
		year   = flag.Int("year", time.Now().Year(), "calendar year to summarise")
		author = flag.String("author", "", "only commits whose author contains this text (name or email)")
		svg    = flag.String("svg", "", "write the 1080x1920 story card to this .svg file")
		pngOut = flag.String("png", "", "write the 1080x1920 story card to this .png file (no other tool needed)")
		theme  = flag.String("theme", "ember", "card theme: "+strings.Join(wrapped.ThemeNames(), ", "))
		badge  = flag.Bool("badge", false, "also print a Markdown badge for your README")
		asJSON = flag.Bool("json", false, "print JSON instead of text")
		ver    = flag.Bool("version", false, "print the version")
	)
	flag.Parse()
	if *ver {
		fmt.Println("Lumio GitWrapped", version)
		return
	}
	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	th, err := wrapped.GetTheme(*theme)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lumio-gitwrapped:", err)
		os.Exit(2)
	}
	cs, repo, repos, err := wrapped.ReadMany(dirs, *year, *author)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lumio-gitwrapped:", err)
		os.Exit(1)
	}
	s := wrapped.Compute(cs, *year, repo)
	if *asJSON {
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		_ = e.Encode(s)
	} else {
		fmt.Print(wrapped.Text(s))
	}
	if len(repos) > 1 {
		fmt.Fprintf(os.Stderr, "scanned %d repositories\n", len(repos))
	}
	if *badge {
		fmt.Println("\n" + wrapped.Badge(s, th))
	}
	if *pngOut != "" {
		f, err := os.Create(*pngOut)
		if err == nil {
			err = wrapped.PNG(f, s, th)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "lumio-gitwrapped:", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "card written to", *pngOut)
	}
	if *svg != "" {
		if err := os.WriteFile(*svg, []byte(wrapped.SVG(s, th)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "lumio-gitwrapped:", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "card written to", *svg)
	}
}
