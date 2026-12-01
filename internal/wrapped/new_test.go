package wrapped

import (
	"bytes"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemes(t *testing.T) {
	if len(ThemeNames()) != 3 {
		t.Fatal(ThemeNames())
	}
	if _, err := GetTheme("nope"); err == nil || !strings.Contains(err.Error(), "ember") {
		t.Fatalf("unknown theme must list the choices: %v", err)
	}
	for _, n := range ThemeNames() {
		th, _ := GetTheme(n)
		if !strings.Contains(SVG(Compute(commits(), 2026, "r"), th), Hex(th.BG)) {
			t.Fatalf("%s: svg must use the theme background", n)
		}
	}
}

func TestPNGIsValidStoryCardForEveryTheme(t *testing.T) {
	s := Compute(commits(), 2026, "demo")
	var first []byte
	for _, n := range ThemeNames() {
		th, _ := GetTheme(n)
		var b bytes.Buffer
		if err := PNG(&b, s, th); err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(&b)
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != 1080 || img.Bounds().Dy() != 1920 {
			t.Fatalf("size %v", img.Bounds())
		}
		r, g, bl, _ := img.At(1070, 10).RGBA()
		bg := th.BG
		_ = bg
		if r+g+bl == 0 {
			t.Fatalf("%s: corner is black, background missing", n)
		}
		if first == nil {
			first = b.Bytes()
		}
	}
}

func TestPNGDrawsTextAndBars(t *testing.T) {
	s := Compute(commits(), 2026, "demo")
	th, _ := GetTheme("paper")
	img := Render(s, th)
	// the big commit count sits around x=90..400, y=300..520: must not be plain background
	bgc := img.RGBAAt(540, 1800)
	found := false
	for y := 330; y < 520 && !found; y++ {
		for x := 90; x < 300; x++ {
			if img.RGBAAt(x, y) != bgc && img.RGBAAt(x, y).R < 80 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("commit count text not drawn")
	}
}

func TestLongPersonaTextFits(t *testing.T) {
	s := Compute(commits(), 2026, "x")
	s.Persona = "Weekend Warrior"
	l := buildLayout(s, themes["ember"])
	for _, o := range l.Texts {
		if o.Runs[0].Text == s.Persona && measure(s.Persona, o.Size, true, 0) > 900 {
			t.Fatal("persona wider than the card")
		}
	}
}

func TestBadge(t *testing.T) {
	s := Compute(commits(), 2026, "r")
	b := Badge(s, themes["ember"])
	if !strings.HasPrefix(b, "![Git Wrapped 2026](https://img.shields.io/badge/Git%20Wrapped%202026-") || strings.Contains(b, " ") && !strings.Contains(b[:20], " ") {
		t.Fatal(b)
	}
	if strings.Contains(b[strings.Index(b, "(")+1:], " ") {
		t.Fatalf("badge url has a space: %s", b)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=T", "-c", "user.email=t@x"}, args...)...)
	c.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-04-02T10:00:00+00:00", "GIT_COMMITTER_DATE=2026-04-02T10:00:00+00:00")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func mkRepo(t *testing.T, root, name string) {
	d := filepath.Join(root, name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, d, "init", "-q")
	os.WriteFile(filepath.Join(d, "main.go"), []byte("package main\n"), 0o644)
	git(t, d, "add", ".")
	git(t, d, "commit", "-q", "-m", "x")
}

func TestMultiRepoScan(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	mkRepo(t, root, "alpha")
	mkRepo(t, root, "beta")
	os.MkdirAll(filepath.Join(root, "node_modules", "junk"), 0o755)
	mkRepo(t, filepath.Join(root, "group"), "gamma") // one level deeper
	repos := FindRepos(root, 2)
	if len(repos) != 3 {
		t.Fatalf("want 3 repos, got %v", repos)
	}
	cs, label, got, err := ReadMany([]string{root}, 2026, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 3 || len(got) != 3 || label != "3 repositories" {
		t.Fatalf("%d commits, %d repos, label %q", len(cs), len(got), label)
	}
	s := Compute(cs, 2026, label)
	if len(s.TopFiles) != 3 || !strings.Contains(s.TopFiles[0].Name, "/main.go") {
		t.Fatalf("files must be prefixed by repo: %+v", s.TopFiles)
	}
	if _, _, _, err := ReadMany([]string{t.TempDir()}, 2026, ""); err == nil {
		t.Fatal("empty folder must be an error")
	}
	one, label1, _, _ := ReadMany([]string{filepath.Join(root, "alpha")}, 2026, "")
	if len(one) != 1 || label1 != "alpha" || one[0].Files[0] != "main.go" {
		t.Fatalf("single repo keeps plain names: %v %q", one, label1)
	}
}
