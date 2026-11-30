<p align="center"><img src="assets/card.png" alt="Example Lumio GitWrapped story card" width="320"></p>

# Lumio GitWrapped

[![CI](https://github.com/lumiocraft/lumio-gitwrapped/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/lumio-gitwrapped/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/lumio-gitwrapped)](https://github.com/lumiocraft/lumio-gitwrapped/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Your year in code, as a shareable story card. Reads your local git history, shows your persona (Night Owl? Early Bird?), your longest streak, when you ship and what you touch most. Offline: nothing is uploaded, no account, no token. Windows, macOS, Linux. Free and open source (MIT).

```
lumio-gitwrapped --year 2026 --svg wrapped.svg path/to/repo
lumio-gitwrapped --author "Alex" --json
```

The card is a 1080x1920 SVG (story size, 9:16). Open it in a browser and screenshot it, or convert it with any SVG tool. It has no external fonts or images, so it renders the same everywhere.

## Real output

Run on a sample repository with 580 commits made at varied hours (generated for this screenshot):

![Terminal output](assets/output.png)

And the card written by `--svg`, opened in Chrome and scaled to half size:

<p align="center"><img src="assets/card-from-sample.png" alt="Card generated from the sample repository" width="320"></p>

## What it shows

- Commits and active days, authors
- Longest streak of consecutive days, busiest day
- Busiest weekday and hour (24-hour bars)
- Lines added and removed, top files and file types
- A persona based on simple, visible rules: Night Owl (35% or more of commits between 22:00 and 05:00), Early Bird (05:00 to 10:00), Weekend Warrior (40% on weekends), Streak Machine (14+ days in a row), Sprinter (15+ commits in a day), otherwise Steady Builder. The reason is printed under the persona.

## Options

`--year N`, `--author TEXT` (matches name or email), `--svg FILE`, `--json`, `--version`. The folder is the last argument (default: current folder).

## Honest limits

- Uses `git log` on your machine, so `git` must be installed. Merge commits are skipped.
- Times are each commit's own recorded timezone. Rebased or imported history can carry odd dates.
- Counts lines changed, not quality or effort. Treat the persona as a fun label.
- Tested with unit tests (parsing including binary files, streaks, tops, personas, SVG escaping and framing) on Linux, Windows and macOS CI, and checked by rendering a card from a generated demo repo in a real browser. The example card is from that demo repo, not a real person.

## Build it yourself

Go 1.22 or newer: `go test ./... && go build .` Pure Go, no cgo.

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
