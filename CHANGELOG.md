# Changelog

## 1.2.0 - 2026-12-03

Renamed from gitwrapped to yearbook. No behavior changes.

## 1.1.1

Colors only. Cards are flat solid colors on a warm charcoal (or cream) base with one amber, orange or green accent chosen for readability on that base.

- The glow, gradient and blur effects are gone from the PNG and SVG renderers: no radial background glows, no gradient bars, no blurred glow text. Bars are solid, their strength is a solid mix of the bar color into the background.
- The `neon` theme (purple and cyan) is now `ember` (amber on charcoal). `--theme neon` still works and maps to `ember`. `sunset` is orange on warm brown. `paper` is amber and green on cream.
- The badge color follows the theme accent (orange instead of magenta).
- README screenshots are re-recorded from the new build on freshly generated sample repositories (550 commits, 234 active days), so the numbers differ from the old screenshots.

## 1.1.0

- `--png FILE`: draws the card straight to a PNG (bundled Go font, no SVG conversion needed).
- Multi-repo mode: pass several folders, or one folder of repos, and the stats are merged.
- Three themes: `neon`, `sunset`, `paper` (`--theme`), for both PNG and SVG.
- `--badge`: prints a Markdown shields.io badge with persona, commits and streak.
- Needs `golang.org/x/image` (BSD-3-Clause) for fonts, see NOTICE.md.

## 1.0.0

- Year-in-code summary from local git history: commits, active days, longest streak, busiest day, weekday and hour, lines added and removed, top files and file types, and a persona (Night Owl, Early Bird, Weekend Warrior, Streak Machine, Sprinter, Steady Builder).
- 1080x1920 portrait SVG story card, dark and glowing, no external fonts or images.
- `--author` filter, `--year`, `--json`.
