package wrapped

import (
	"fmt"
	"html"
	"strings"
)

// Card size: 1080x1920, the 9:16 story format.
const (
	CardW = 1080
	CardH = 1920
)

type run struct {
	Text string
	Col  string // #rrggbb
	Bold bool
}

type textOp struct {
	X, Y    int
	Size    float64
	Bold    bool
	Spacing float64
	Glow    bool
	Runs    []run
}

type barOp struct {
	X, Y, W, H int
	Alpha      float64
}

// layout is the drawing plan shared by the SVG and PNG renderers.
type layout struct {
	T     Theme
	Texts []textOp
	Bars  []barOp
	Label string
}

func buildLayout(s Stats, t Theme) layout {
	l := layout{T: t, Label: fmt.Sprintf("Git wrapped %d for %s", s.Year, s.Repo)}
	add := func(x, y int, size float64, bold bool, sp float64, glow bool, runs ...run) {
		l.Texts = append(l.Texts, textOp{X: x, Y: y, Size: size, Bold: bold, Spacing: sp, Glow: glow && t.GlowText, Runs: runs})
	}
	c := Hex
	add(90, 170, 44, false, 8, false, run{Text: fmt.Sprintf("GIT WRAPPED %d", s.Year), Col: c(t.Title)})
	add(90, 240, 56, true, 0, false, run{Text: trunc(s.Repo, 24), Col: c(t.Text)})
	add(90, 520, 260, true, 0, true, run{Text: fmt.Sprint(s.Commits), Col: c(t.Text)})
	sub := fmt.Sprintf("commits on %d days", s.ActiveDays)
	add(90, 580, 46, false, 0, false, run{Text: sub, Col: c(t.Muted)})
	add(90, 760, 40, false, 6, false, run{Text: "YOU WERE A", Col: c(t.Accent)})
	psize := 104.0
	for psize > 56 && measure(s.Persona, psize, true, 0) > 900 {
		psize -= 4
	}
	add(90, 860, psize, true, 0, true, run{Text: s.Persona, Col: c(t.Gold)})
	why := s.PersonaWhy
	wsize := 36.0
	for wsize > 24 && measure(why, wsize, false, 0) > 900 {
		wsize -= 2
	}
	add(90, 920, wsize, false, 0, false, run{Text: why, Col: c(t.Muted)})
	add(90, 1060, 34, false, 4, false, run{Text: "WHEN YOU SHIP", Col: c(t.Muted)})
	max := 1
	for _, v := range s.Hour {
		if v > max {
			max = v
		}
	}
	for h := 0; h < 24; h++ {
		bh := 6 + s.Hour[h]*220/max
		l.Bars = append(l.Bars, barOp{X: 90 + h*40, Y: 1330 - bh, W: 28, H: bh, Alpha: 0.35 + 0.65*float64(s.Hour[h])/float64(max)})
	}
	add(90, 1375, 26, false, 0, false, run{Text: "00h", Col: c(t.Faint)})
	add(530, 1375, 26, false, 0, false, run{Text: "12h", Col: c(t.Faint)})
	add(960, 1375, 26, false, 0, false, run{Text: "23h", Col: c(t.Faint)})
	ph, _ := s.PeakHour()
	add(90, 1480, 44, false, 0, false, run{Text: "Longest streak: ", Col: c(t.Text)}, run{Text: fmt.Sprintf("%d days", s.LongestStreak), Col: c(t.Accent2), Bold: true})
	add(90, 1550, 44, false, 0, false, run{Text: "Busiest day: ", Col: c(t.Text)}, run{Text: fmt.Sprintf("%ss, peak %02d:00", s.PeakWeekday(), ph), Col: c(t.Accent), Bold: true})
	add(90, 1620, 44, false, 0, false, run{Text: "Lines: ", Col: c(t.Text)}, run{Text: fmt.Sprintf("+%d ", s.Added), Col: c(t.Plus)}, run{Text: fmt.Sprintf("-%d", s.Deleted), Col: c(t.Minus)})
	if len(s.TopExt) > 0 {
		var ex []string
		for _, e := range s.TopExt[:min(3, len(s.TopExt))] {
			ex = append(ex, e.Name)
		}
		add(90, 1690, 44, false, 0, false, run{Text: "Top types: ", Col: c(t.Text)}, run{Text: strings.Join(ex, "  "), Col: c(t.Gold), Bold: true})
	}
	add(90, 1840, 30, false, 0, false, run{Text: "made locally with Lumio GitWrapped. No upload.", Col: c(t.Faint)})
	return l
}

// SVG renders the 1080x1920 portrait story card with no external fonts or images.
func SVG(s Stats, t Theme) string {
	l := buildLayout(s, t)
	esc := html.EscapeString
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }
	w(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n", CardW, CardH, CardW, CardH, esc(l.Label))
	w(`<defs><radialGradient id="g1" cx="20%%" cy="10%%" r="80%%"><stop offset="0" stop-color="%s" stop-opacity=".55"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, Hex(t.Glow1), Hex(t.Glow1))
	w(`<radialGradient id="g2" cx="90%%" cy="80%%" r="70%%"><stop offset="0" stop-color="%s" stop-opacity=".4"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, Hex(t.Glow2), Hex(t.Glow2))
	w(`<linearGradient id="bar" x1="0" y1="1" x2="0" y2="0"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`, Hex(t.BarBottom), Hex(t.BarTop))
	w(`<filter id="glow"><feGaussianBlur stdDeviation="8" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter></defs>` + "\n")
	w(`<rect width="%d" height="%d" fill="%s"/><rect width="%d" height="%d" fill="url(#g1)"/><rect width="%d" height="%d" fill="url(#g2)"/>`+"\n", CardW, CardH, Hex(t.BG), CardW, CardH, CardW, CardH)
	for _, bo := range l.Bars {
		w(`<rect x="%d" y="%d" width="%d" height="%d" rx="6" fill="url(#bar)" opacity="%.2f"/>`+"\n", bo.X, bo.Y, bo.W, bo.H, bo.Alpha)
	}
	for _, o := range l.Texts {
		attrs := fmt.Sprintf(`x="%d" y="%d" font-size="%g" font-family="Segoe UI, Helvetica, Arial, sans-serif"`, o.X, o.Y, o.Size)
		if o.Spacing != 0 {
			attrs += fmt.Sprintf(` letter-spacing="%g"`, o.Spacing)
		}
		if o.Bold {
			attrs += ` font-weight="700"`
		}
		if o.Glow {
			attrs += ` filter="url(#glow)"`
		}
		if len(o.Runs) == 1 {
			w(`<text %s fill="%s">%s</text>`+"\n", attrs, o.Runs[0].Col, esc(o.Runs[0].Text))
			continue
		}
		w(`<text %s fill="%s">`, attrs, o.Runs[0].Col)
		for _, r := range o.Runs {
			if r.Bold {
				w(`<tspan fill="%s" font-weight="700">%s</tspan>`, r.Col, esc(r.Text))
			} else {
				w(`<tspan fill="%s">%s</tspan>`, r.Col, esc(r.Text))
			}
		}
		w("</text>\n")
	}
	w("</svg>\n")
	return b.String()
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Text is the plain summary.
func Text(s Stats) string {
	ph, pn := s.PeakHour()
	var b strings.Builder
	fmt.Fprintf(&b, "Git Wrapped %d - %s\n", s.Year, s.Repo)
	fmt.Fprintf(&b, "Commits: %d on %d days (%d author(s))\n", s.Commits, s.ActiveDays, s.Authors)
	fmt.Fprintf(&b, "Persona: %s (%s)\n", s.Persona, s.PersonaWhy)
	fmt.Fprintf(&b, "Longest streak: %d days (ended %s)\n", s.LongestStreak, s.StreakEnd)
	fmt.Fprintf(&b, "Busiest day: %s with %d commits\n", s.BusiestDay, s.BusiestCount)
	fmt.Fprintf(&b, "Busiest weekday: %s, peak hour %02d:00 (%d commits)\n", s.PeakWeekday(), ph, pn)
	fmt.Fprintf(&b, "Lines: +%d -%d\n", s.Added, s.Deleted)
	fmt.Fprintf(&b, "Top files:")
	for _, f := range s.TopFiles {
		fmt.Fprintf(&b, " %s(%d)", f.Name, f.N)
	}
	fmt.Fprintf(&b, "\nTop types:")
	for _, f := range s.TopExt {
		fmt.Fprintf(&b, " %s(%d)", f.Name, f.N)
	}
	b.WriteString("\n")
	return b.String()
}
