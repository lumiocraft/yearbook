<p align="center"><img src="assets/card.png" alt="Example Lumio GitWrapped story card" width="320"></p>

# Lumio GitWrapped

[![CI](https://github.com/lumiocraft/lumio-gitwrapped/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/lumio-gitwrapped/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/lumio-gitwrapped?color=555555)](https://github.com/lumiocraft/lumio-gitwrapped/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE)

Your year in code, as a shareable story card. Reads your local git history, shows your persona (Night Owl? Early Bird?), your longest streak, when you ship and what you touch most. Scan one repo or a whole folder of them. Writes a ready-to-post PNG directly, in three themes. Offline: nothing is uploaded, no account, no token. Windows, macOS, Linux. Free and open source (MIT).

## Install and use

Download the ZIP for your system from [Releases](https://github.com/lumiocraft/lumio-gitwrapped/releases/latest), unzip, and run it (needs `git` on your PATH). Or build it: `go install github.com/lumiocraft/lumio-gitwrapped@latest`.

```
lumio-gitwrapped --year 2026 --png wrapped.png                 # current folder
lumio-gitwrapped --year 2026 --png wrapped.png ~/code          # every repo under ~/code
lumio-gitwrapped --theme sunset --author "Alex" --png me.png ~/code ~/work
lumio-gitwrapped --badge                                       # Markdown badge for your README
```

The card is 1080x1920 (story size, 9:16). The PNG is drawn by the program itself with a bundled font, so there is no SVG converter or browser step. `--svg` still writes the same card as an SVG.

## Real output

Run on three generated sample repositories (550 commits, made at varied hours, for this screenshot):

![Terminal output](assets/output.png)

The card written by `--png`, in the three themes (`ember` default, `sunset`, `paper`):

![The three card themes](assets/themes.png)

## What it shows

- Commits and active days, authors
- Longest streak of consecutive days, busiest day
- Busiest weekday and hour (24-hour bars)
- Lines added and removed, top files and file types
- A persona based on simple, visible rules: Night Owl (35% or more of commits between 22:00 and 05:00), Early Bird (05:00 to 10:00), Weekend Warrior (40% on weekends), Streak Machine (14+ days in a row), Sprinter (15+ commits in a day), otherwise Steady Builder. The reason is printed under the persona.

## Options

| Option | What it does |
| --- | --- |
| `--year N` | Calendar year (default: this year) |
| `--author TEXT` | Only commits whose author name or email contains TEXT |
| `--png FILE` | Write the 1080x1920 card as PNG |
| `--svg FILE` | Write the card as SVG |
| `--theme NAME` | `ember` (default), `sunset` or `paper` |
| `--badge` | Print a Markdown shields.io badge with your persona, commits and streak |
| `--json` | Print JSON instead of text |
| `--version` | Print the version |

Folders are the last arguments (default: current folder). A folder that is not a repo is searched two levels down, skipping hidden folders, `node_modules` and `vendor`. With several repos the numbers are merged and file names are prefixed with the repo name.

## Honest limits

- Uses `git log` on your machine, so `git` must be installed. Merge commits are skipped.
- Times are each commit's own recorded timezone. Rebased or imported history can carry odd dates.
- Counts lines changed, not quality or effort. Treat the persona as a fun label.
- Tested with unit tests (parsing including binary files, streaks, tops, personas, themes, SVG escaping, PNG size and drawing, multi-repo scan on real temporary git repos, badge format) on Linux, Windows and macOS CI. The screenshots come from generated sample repositories, not a real person.
- The badge is a static shields.io URL built from your numbers. The tool itself never uses the network.
- The PNG uses the bundled Go font; the SVG uses your system font (Segoe UI, Helvetica or Arial), so letter widths can differ slightly.

## Build it yourself

Go 1.22 or newer: `go test ./... && go build .` Pure Go, no cgo (one dependency: golang.org/x/image).

## License

MIT, see [LICENSE](LICENSE).

## Verify your download

Each release includes `SHA256SUMS.txt`. Check your ZIP before running it:

```
# Linux / macOS
sha256sum -c SHA256SUMS.txt --ignore-missing
# Windows PowerShell
Get-FileHash .\<zip-name>.zip -Algorithm SHA256
```
