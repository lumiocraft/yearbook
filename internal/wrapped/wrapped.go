// Package wrapped turns git history into "year in code" statistics. Pure functions, no network.
package wrapped

import (
	"bufio"
	"fmt"
	"os/exec"
	"path"
	"sort"
	"strings"
	"time"
)

// Commit is one parsed commit.
type Commit struct {
	When   time.Time
	Author string
	Files  []string
	Add    int
	Del    int
}

// Stats is the summary.
type Stats struct {
	Year           int
	Repo           string
	Commits        int
	ActiveDays     int
	LongestStreak  int
	StreakEnd      string
	BusiestDay     string
	BusiestCount   int
	Weekday        [7]int
	Hour           [24]int
	Added, Deleted int
	TopFiles       []Count
	TopExt         []Count
	Persona        string
	PersonaWhy     string
	Authors        int
}

// Count is a name with a number.
type Count struct {
	Name string
	N    int
}

// ReadGit reads commits of the given year from a repo folder with plain `git log`.
// author filters by substring of "name <email>" (empty = everyone).
func ReadGit(dir string, year int, author string) ([]Commit, string, error) {
	since := fmt.Sprintf("%d-01-01T00:00:00", year)
	until := fmt.Sprintf("%d-01-01T00:00:00", year+1)
	args := []string{"-C", dir, "log", "--since=" + since, "--until=" + until, "--no-merges", "--numstat", "--date=iso-strict", "--pretty=format:@@%ad|%an <%ae>"}
	if author != "" {
		args = append(args, "--author="+author)
	}
	cmd := exec.Command("git", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	cs := Parse(bufio.NewScanner(out))
	if err := cmd.Wait(); err != nil {
		return nil, "", fmt.Errorf("git log failed (is %q a git repo?): %w", dir, err)
	}
	top, _ := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	return cs, path.Base(strings.TrimSpace(strings.ReplaceAll(string(top), "\\", "/"))), nil
}

// Parse reads `git log --numstat --pretty=format:@@date|author` output.
func Parse(sc *bufio.Scanner) []Commit {
	var out []Commit
	var cur *Commit
	flush := func() {
		if cur != nil {
			out = append(out, *cur)
		}
	}
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "@@") {
			flush()
			cur = nil
			parts := strings.SplitN(l[2:], "|", 2)
			if len(parts) != 2 {
				continue
			}
			t, err := time.Parse(time.RFC3339, parts[0])
			if err != nil {
				continue
			}
			cur = &Commit{When: t, Author: parts[1]}
			continue
		}
		if cur == nil || l == "" {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			continue
		}
		var a, d int
		fmt.Sscanf(f[0], "%d", &a) // "-" for binary files stays 0
		fmt.Sscanf(f[1], "%d", &d)
		cur.Add += a
		cur.Del += d
		cur.Files = append(cur.Files, f[2])
	}
	flush()
	return out
}

func topN(m map[string]int, n int) []Count {
	var cs []Count
	for k, v := range m {
		cs = append(cs, Count{k, v})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].N != cs[j].N {
			return cs[i].N > cs[j].N
		}
		return cs[i].Name < cs[j].Name
	})
	if len(cs) > n {
		cs = cs[:n]
	}
	return cs
}

// Compute builds the statistics. Dates are taken in each commit's own timezone.
func Compute(cs []Commit, year int, repo string) Stats {
	s := Stats{Year: year, Repo: repo, Commits: len(cs)}
	days := map[string]int{}
	files := map[string]int{}
	exts := map[string]int{}
	authors := map[string]bool{}
	for _, c := range cs {
		d := c.When.Format("2006-01-02")
		days[d]++
		s.Weekday[int(c.When.Weekday())]++
		s.Hour[c.When.Hour()]++
		s.Added += c.Add
		s.Deleted += c.Del
		authors[c.Author] = true
		for _, f := range c.Files {
			files[f]++
			e := strings.ToLower(path.Ext(f))
			if e == "" {
				e = "(none)"
			}
			exts[e]++
		}
	}
	s.Authors = len(authors)
	s.ActiveDays = len(days)
	var keys []string
	for d, n := range days {
		keys = append(keys, d)
		if n > s.BusiestCount || (n == s.BusiestCount && d < s.BusiestDay) {
			s.BusiestCount, s.BusiestDay = n, d
		}
	}
	sort.Strings(keys)
	run, best := 0, 0
	var prev time.Time
	for _, k := range keys {
		t, _ := time.Parse("2006-01-02", k)
		if !prev.IsZero() && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
			s.StreakEnd = k
		}
		prev = t
	}
	s.LongestStreak = best
	s.TopFiles = topN(files, 5)
	s.TopExt = topN(exts, 5)
	s.Persona, s.PersonaWhy = persona(s)
	return s
}

func persona(s Stats) (string, string) {
	if s.Commits == 0 {
		return "Ghost", "no commits found for this year"
	}
	night, morning := 0, 0
	for h := 0; h < 24; h++ {
		if h >= 22 || h < 5 {
			night += s.Hour[h]
		}
		if h >= 5 && h < 10 {
			morning += s.Hour[h]
		}
	}
	we := s.Weekday[0] + s.Weekday[6]
	switch {
	case float64(night)/float64(s.Commits) >= 0.35:
		return "Night Owl", fmt.Sprintf("%d%% of commits between 22:00 and 05:00", night*100/s.Commits)
	case float64(morning)/float64(s.Commits) >= 0.35:
		return "Early Bird", fmt.Sprintf("%d%% of commits between 05:00 and 10:00", morning*100/s.Commits)
	case float64(we)/float64(s.Commits) >= 0.4:
		return "Weekend Warrior", fmt.Sprintf("%d%% of commits on Saturday or Sunday", we*100/s.Commits)
	case s.LongestStreak >= 14:
		return "Streak Machine", fmt.Sprintf("%d days in a row", s.LongestStreak)
	case s.BusiestCount >= 15:
		return "Sprinter", fmt.Sprintf("%d commits in one day (%s)", s.BusiestCount, s.BusiestDay)
	}
	return "Steady Builder", "commits spread evenly through the day and week"
}

// PeakHour returns the busiest hour and its count.
func (s Stats) PeakHour() (int, int) {
	h, n := 0, -1
	for i, v := range s.Hour {
		if v > n {
			h, n = i, v
		}
	}
	return h, n
}

// PeakWeekday returns the busiest weekday name.
func (s Stats) PeakWeekday() string {
	d, n := 0, -1
	for i, v := range s.Weekday {
		if v > n {
			d, n = i, v
		}
	}
	return time.Weekday(d).String()
}
