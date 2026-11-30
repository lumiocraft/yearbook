package wrapped

import (
	"fmt"
	"html"
	"strings"
)

// SVG renders a 1080x1920 portrait story card: dark, glowing, no external fonts or images.
func SVG(s Stats) string {
	esc := html.EscapeString
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }
	w(`<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="1920" viewBox="0 0 1080 1920" role="img" aria-label="Git wrapped %d for %s">`+"\n", s.Year, esc(s.Repo))
	w(`<defs><radialGradient id="g1" cx="20%%" cy="10%%" r="80%%"><stop offset="0" stop-color="#7c4dff" stop-opacity=".55"/><stop offset="1" stop-color="#7c4dff" stop-opacity="0"/></radialGradient>`)
	w(`<radialGradient id="g2" cx="90%%" cy="80%%" r="70%%"><stop offset="0" stop-color="#00e5ff" stop-opacity=".4"/><stop offset="1" stop-color="#00e5ff" stop-opacity="0"/></radialGradient>`)
	w(`<linearGradient id="bar" x1="0" y1="1" x2="0" y2="0"><stop offset="0" stop-color="#7c4dff"/><stop offset="1" stop-color="#ff2dd2"/></linearGradient>`)
	w(`<filter id="glow"><feGaussianBlur stdDeviation="8" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter></defs>` + "\n")
	w(`<rect width="1080" height="1920" fill="#07050f"/><rect width="1080" height="1920" fill="url(#g1)"/><rect width="1080" height="1920" fill="url(#g2)"/>` + "\n")
	f := `font-family="Segoe UI, Helvetica, Arial, sans-serif"`
	w(`<text x="90" y="170" fill="#b388ff" font-size="44" letter-spacing="8" %s>GIT WRAPPED %d</text>`+"\n", f, s.Year)
	w(`<text x="90" y="240" fill="#ffffff" font-size="56" font-weight="700" %s>%s</text>`+"\n", f, esc(trunc(s.Repo, 24)))
	w(`<text x="90" y="520" fill="#ffffff" font-size="260" font-weight="800" filter="url(#glow)" %s>%d</text>`+"\n", f, s.Commits)
	w(`<text x="90" y="580" fill="#9aa0c8" font-size="46" %s>commits on %d days</text>`+"\n", f, s.ActiveDays)
	w(`<text x="90" y="760" fill="#00e5ff" font-size="40" letter-spacing="6" %s>YOU WERE A</text>`+"\n", f)
	w(`<text x="90" y="860" fill="#ffd166" font-size="104" font-weight="800" filter="url(#glow)" %s>%s</text>`+"\n", f, esc(s.Persona))
	w(`<text x="90" y="920" fill="#9aa0c8" font-size="36" %s>%s</text>`+"\n", f, esc(s.PersonaWhy))
	// hour bars
	max := 1
	for _, v := range s.Hour {
		if v > max {
			max = v
		}
	}
	w(`<text x="90" y="1060" fill="#9aa0c8" font-size="34" letter-spacing="4" %s>WHEN YOU SHIP</text>`+"\n", f)
	for h := 0; h < 24; h++ {
		bh := 6 + s.Hour[h]*220/max
		w(`<rect x="%d" y="%d" width="28" height="%d" rx="6" fill="url(#bar)" opacity="%.2f"/>`+"\n", 90+h*40, 1330-bh, bh, 0.35+0.65*float64(s.Hour[h])/float64(max))
	}
	w(`<text x="90" y="1375" fill="#6b6f98" font-size="26" %s>00h</text><text x="530" y="1375" fill="#6b6f98" font-size="26" %s>12h</text><text x="960" y="1375" fill="#6b6f98" font-size="26" %s>23h</text>`+"\n", f, f, f)
	ph, _ := s.PeakHour()
	w(`<text x="90" y="1480" fill="#ffffff" font-size="44" %s>Longest streak: <tspan fill="#ff2dd2" font-weight="700">%d days</tspan></text>`+"\n", f, s.LongestStreak)
	w(`<text x="90" y="1550" fill="#ffffff" font-size="44" %s>Busiest day: <tspan fill="#00e5ff" font-weight="700">%s</tspan></text>`+"\n", f, esc(s.PeakWeekday()+"s, peak "+fmt.Sprintf("%02d:00", ph)))
	w(`<text x="90" y="1620" fill="#ffffff" font-size="44" %s>Lines: <tspan fill="#7aff9c">+%d</tspan> <tspan fill="#ff5a6e">-%d</tspan></text>`+"\n", f, s.Added, s.Deleted)
	if len(s.TopExt) > 0 {
		var ex []string
		for _, e := range s.TopExt[:min(3, len(s.TopExt))] {
			ex = append(ex, e.Name)
		}
		w(`<text x="90" y="1690" fill="#ffffff" font-size="44" %s>Top types: <tspan fill="#ffd166" font-weight="700">%s</tspan></text>`+"\n", f, esc(strings.Join(ex, "  ")))
	}
	w(`<text x="90" y="1840" fill="#4b4f78" font-size="30" %s>made locally with Lumio GitWrapped. No upload.</text>`+"\n", f)
	w(`</svg>` + "\n")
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
