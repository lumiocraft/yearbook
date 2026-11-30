# Changelog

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
