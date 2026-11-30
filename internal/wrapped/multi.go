package wrapped

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// FindRepos returns the git repositories at or below dir (at most maxDepth folders deep).
// A folder that is itself a repo is returned alone and not searched further.
func FindRepos(dir string, maxDepth int) []string {
	var out []string
	var walk func(d string, depth int)
	walk = func(d string, depth int) {
		if isRepo(d) {
			out = append(out, d)
			return
		}
		if depth >= maxDepth {
			return
		}
		ents, err := os.ReadDir(d)
		if err != nil {
			return
		}
		for _, e := range ents {
			n := e.Name()
			if !e.IsDir() || strings.HasPrefix(n, ".") || n == "node_modules" || n == "vendor" {
				continue
			}
			walk(filepath.Join(d, n), depth+1)
		}
	}
	walk(dir, 0)
	sort.Strings(out)
	return out
}

// ReadMany reads every repo found under the given folders and merges the commits. With more than one
// repo, file names are prefixed with the repo name so equal paths in different repos stay apart.
// It returns the merged commits, a label for the card, and the repos that were read.
func ReadMany(dirs []string, year int, author string) ([]Commit, string, []string, error) {
	var repos []string
	seen := map[string]bool{}
	for _, d := range dirs {
		abs, err := filepath.Abs(d)
		if err != nil {
			return nil, "", nil, err
		}
		for _, r := range FindRepos(abs, 2) {
			if !seen[r] {
				seen[r] = true
				repos = append(repos, r)
			}
		}
	}
	if len(repos) == 0 {
		return nil, "", nil, fmt.Errorf("no git repository found in %s", strings.Join(dirs, ", "))
	}
	var all []Commit
	var first string
	for _, r := range repos {
		cs, name, err := ReadGit(r, year, author)
		if err != nil {
			return nil, "", nil, err
		}
		if first == "" {
			first = name
		}
		if len(repos) > 1 {
			for i := range cs {
				for j, f := range cs[i].Files {
					cs[i].Files[j] = name + "/" + f
				}
			}
		}
		all = append(all, cs...)
	}
	label := first
	if len(repos) > 1 {
		label = fmt.Sprintf("%d repositories", len(repos))
	}
	return all, label, repos, nil
}
