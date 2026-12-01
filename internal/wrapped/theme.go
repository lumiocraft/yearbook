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
	BG                        color.RGBA
	Title, Text, Muted, Faint color.RGBA
	Accent, Accent2, Gold     color.RGBA
	Bar                       color.RGBA
	Plus, Minus               color.RGBA
}

func rgb(h uint32) color.RGBA { return color.RGBA{uint8(h >> 16), uint8(h >> 8), uint8(h), 255} }

// Every colour is a flat solid. Hues stay in the warm half of the wheel (red, orange, amber, green).
var themes = map[string]Theme{
	"ember": {Name: "ember", BG: rgb(0x1c1917),
		Title: rgb(0xfbbf24), Text: rgb(0xfff7ed), Muted: rgb(0xb8a99a), Faint: rgb(0x6b5e53),
		Accent: rgb(0xf59e0b), Accent2: rgb(0xfb923c), Gold: rgb(0xfcd34d),
		Bar: rgb(0xf59e0b), Plus: rgb(0x86d17a), Minus: rgb(0xf87171)},
	"sunset": {Name: "sunset", BG: rgb(0x1f1410),
		Title: rgb(0xffb27a), Text: rgb(0xfff4ec), Muted: rgb(0xd4a898), Faint: rgb(0x85604f),
		Accent: rgb(0xffc857), Accent2: rgb(0xff7a3d), Gold: rgb(0xffd98e),
		Bar: rgb(0xff7a3d), Plus: rgb(0xb8f2a0), Minus: rgb(0xff8a8a)},
	"paper": {Name: "paper", BG: rgb(0xf7f3ea),
		Title: rgb(0xb45309), Text: rgb(0x1c1917), Muted: rgb(0x5c5349), Faint: rgb(0x8c8378),
		Accent: rgb(0x15803d), Accent2: rgb(0xc2410c), Gold: rgb(0xb36b00),
		Bar: rgb(0xb45309), Plus: rgb(0x15803d), Minus: rgb(0xb91c1c)},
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
	n := strings.ToLower(name)
	if n == "neon" { // 1.1.0 default name, kept so old command lines still work
		n = "ember"
	}
	t, ok := themes[n]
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
