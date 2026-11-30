// Lumio GitWrapped: a "year in code" card from your local git history. Offline, no upload.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/lumiocraft/lumio-gitwrapped/internal/wrapped"
)

var version = "1.0.0"

func main() {
	var (
		year   = flag.Int("year", time.Now().Year(), "calendar year to summarise")
		author = flag.String("author", "", "only commits whose author contains this text (name or email)")
		svg    = flag.String("svg", "", "write the 1080x1920 story card to this .svg file")
		asJSON = flag.Bool("json", false, "print JSON instead of text")
		ver    = flag.Bool("version", false, "print the version")
	)
	flag.Parse()
	if *ver {
		fmt.Println("Lumio GitWrapped", version)
		return
	}
	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	cs, repo, err := wrapped.ReadGit(dir, *year, *author)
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
	if *svg != "" {
		if err := os.WriteFile(*svg, []byte(wrapped.SVG(s)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "lumio-gitwrapped:", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "card written to", *svg)
	}
}
