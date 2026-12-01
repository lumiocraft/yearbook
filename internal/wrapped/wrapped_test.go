package wrapped

import (
	"bufio"
	"strings"
	"testing"
	"time"
)

const sample = `@@2026-03-01T23:30:00+02:00|A <a@x>
1	0	main.go
5	2	README.md

@@2026-03-02T23:10:00+02:00|A <a@x>
3	3	main.go

@@2026-03-03T01:10:00+02:00|B <b@x>
-	-	logo.png
2	1	main.go

@@2026-03-10T09:00:00+02:00|A <a@x>
1	1	x.py
`

func commits() []Commit { return Parse(bufio.NewScanner(strings.NewReader(sample))) }

func TestParse(t *testing.T) {
	cs := commits()
	if len(cs) != 4 {
		t.Fatalf("want 4 commits, got %d", len(cs))
	}
	if cs[2].Add != 2 || cs[2].Del != 1 || len(cs[2].Files) != 2 {
		t.Fatalf("binary file line must count as a file with 0 lines: %+v", cs[2])
	}
}

func TestComputeStreakAndTops(t *testing.T) {
	s := Compute(commits(), 2026, "demo")
	if s.Commits != 4 || s.ActiveDays != 4 || s.Authors != 2 {
		t.Fatalf("%+v", s)
	}
	if s.LongestStreak != 3 || s.StreakEnd != "2026-03-03" {
		t.Fatalf("streak %d end %s", s.LongestStreak, s.StreakEnd)
	}
	if s.TopFiles[0].Name != "main.go" || s.TopFiles[0].N != 3 {
		t.Fatalf("%+v", s.TopFiles)
	}
	if s.Added != 12 || s.Deleted != 7 {
		t.Fatalf("lines +%d -%d", s.Added, s.Deleted)
	}
	if s.Persona != "Night Owl" {
		t.Fatalf("persona %s", s.Persona)
	}
}

func TestPersonas(t *testing.T) {
	mk := func(hour int, n int) []Commit {
		var cs []Commit
		for i := 0; i < n; i++ {
			cs = append(cs, Commit{When: time.Date(2026, 5, 1+i*3, hour, 0, 0, 0, time.UTC)})
		}
		return cs
	}
	if p := Compute(mk(7, 6), 2026, "r").Persona; p != "Early Bird" {
		t.Fatal(p)
	}
	if p := Compute(mk(14, 6), 2026, "r").Persona; p != "Steady Builder" && p != "Weekend Warrior" {
		t.Fatal(p)
	}
	if p := Compute(nil, 2026, "r").Persona; p != "Ghost" {
		t.Fatal(p)
	}
}

func TestSVGIsWellFormedAndEscaped(t *testing.T) {
	s := Compute(commits(), 2026, `<script>&"x"`)
	svg := SVG(s, themes["ember"])
	if strings.Contains(svg, "<script>") {
		t.Fatal("repo name must be escaped")
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.HasSuffix(strings.TrimSpace(svg), "</svg>") {
		t.Fatal("svg framing")
	}
	if strings.Count(svg, "<rect") < 24 {
		t.Fatal("hour bars missing")
	}
	if strings.Contains(svg, "http://") && strings.Count(svg, "http://") > 1 {
		t.Fatal("no external references allowed")
	}
}

func TestEmptyHistoryDoesNotPanic(t *testing.T) {
	s := Compute(nil, 2026, "e")
	_ = SVG(s, themes["ember"])
	_ = Text(s)
}
