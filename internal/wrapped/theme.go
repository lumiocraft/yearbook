package wrapped

import (
	"fmt"
	"image/color"
	"sort"
	"strings"
)

// Theme holds every colour a card uses, so the SVG and PNG renderers stay identical.
type Theme struct {
	Name                      string
	BG, Glow1, Glow2          color.RGBA
	Title, Text, Muted, Faint color.RGBA
	Accent, Accent2, Gold     color.RGBA
	BarTop, BarBottom         color.RGBA
	Plus, Minus               color.RGBA
	GlowText                  bool
}

func rgb(h uint32) color.RGBA { return color.RGBA{uint8(h >> 16), uint8(h >> 8), uint8(h), 255} }

var themes = map[string]Theme{
	"neon": {Name: "neon", BG: rgb(0x07050f), Glow1: rgb(0x7c4dff), Glow2: rgb(0x00e5ff),
		Title: rgb(0xb388ff), Text: rgb(0xffffff), Muted: rgb(0x9aa0c8), Faint: rgb(0x4b4f78),
		Accent: rgb(0x00e5ff), Accent2: rgb(0xff2dd2), Gold: rgb(0xffd166),
		BarTop: rgb(0xff2dd2), BarBottom: rgb(0x7c4dff), Plus: rgb(0x7aff9c), Minus: rgb(0xff5a6e), GlowText: true},
	"sunset": {Name: "sunset", BG: rgb(0x1a0b14), Glow1: rgb(0xff6b3d), Glow2: rgb(0xff2e7e),
		Title: rgb(0xffb199), Text: rgb(0xfff4ec), Muted: rgb(0xd9a7a0), Faint: rgb(0x8a5a62),
		Accent: rgb(0xffc857), Accent2: rgb(0xff7a59), Gold: rgb(0xffd98e),
		BarTop: rgb(0xffc857), BarBottom: rgb(0xff2e7e), Plus: rgb(0xb8f2a0), Minus: rgb(0xff8a8a), GlowText: true},
	"paper": {Name: "paper", BG: rgb(0xf7f3ea), Glow1: rgb(0xd9c9ff), Glow2: rgb(0xbfeee6),
		Title: rgb(0x5b3fd1), Text: rgb(0x16141f), Muted: rgb(0x5c586b), Faint: rgb(0x8c879b),
		Accent: rgb(0x0a7f8f), Accent2: rgb(0xb3237f), Gold: rgb(0xb36b00),
		BarTop: rgb(0x5b3fd1), BarBottom: rgb(0x0a7f8f), Plus: rgb(0x1a7f3c), Minus: rgb(0xc1293b), GlowText: false},
}

// ThemeNames lists the built-in themes, sorted.
func ThemeNames() []string {
	var n []string
	for k := range themes {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// GetTheme looks a theme up by name.
func GetTheme(name string) (Theme, error) {
	t, ok := themes[strings.ToLower(name)]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q (choose: %s)", name, strings.Join(ThemeNames(), ", "))
	}
	return t, nil
}

// Hex returns #rrggbb.
func Hex(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// Badge returns a Markdown shields.io badge for the README of the person's profile or project.
// It is a static URL built from the numbers; nothing is uploaded.
func Badge(s Stats, t Theme) string {
	enc := func(x string) string {
		x = strings.ReplaceAll(x, "-", "--")
		x = strings.ReplaceAll(x, "_", "__")
		return strings.ReplaceAll(x, " ", "%20")
	}
	label := fmt.Sprintf("Git Wrapped %d", s.Year)
	msg := fmt.Sprintf("%s | %d commits | %d day streak", s.Persona, s.Commits, s.LongestStreak)
	msg = strings.ReplaceAll(enc(msg), "|", "%7C")
	return fmt.Sprintf("![%s](https://img.shields.io/badge/%s-%s-%s)", label, enc(label), msg, strings.TrimPrefix(Hex(t.Accent2), "#"))
}
