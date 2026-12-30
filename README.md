# CronoBot

[![License](https://img.shields.io/github/license/bruzit/cronobot)](LICENSE)
[![Last commit](https://img.shields.io/github/last-commit/bruzit/cronobot)](https://github.com/bruzit/cronobot/commits)
[![MegaLinter](https://github.com/bruzit/cronobot/actions/workflows/megalinter.yaml/badge.svg)](https://github.com/bruzit/cronobot/actions/workflows/megalinter.yaml)
[![Go](https://github.com/bruzit/cronobot/actions/workflows/go.yaml/badge.svg)](https://github.com/bruzit/cronobot/actions/workflows/go.yaml)
[![Semantic Release](https://github.com/bruzit/cronobot/actions/workflows/semantic-release.yaml/badge.svg)](https://github.com/bruzit/cronobot/actions/workflows/semantic-release.yaml)

Linux task scheduler that wakes the machine by RTC alarm when a task is due, runs it, and powers off when idle. The machine runs only when there is work, which saves energy and noise.

Maturity: `v0`, best-effort support.

## Features

Planned (this list is the specification):

- Tasks: any script or executable, possibly long-running; a time window is a long-running task (e.g. `sleep 44200`).
- One scheduler for many tasks; power decisions use the next due run across all of them.
- Schedules: cron-style, or an interval plus an offset.
- Per task: run-as user, working directory, environment, timeout, overlap mode (skip, queue or parallel), network-online required or not, optional pre-run hook (e.g. check or wake the backup source).
- Task context in environment variables: run ID, run type (regular or unexpected), scheduled time, previous run time, missed count.
- Missed runs: last run times and pending runs in a state file that survives reboots and power loss; the task decides what to do with the missed count.
- Power: RTC alarm at the next due run minus a lead time (POST, boot, services, idle; default 15–20 min); suspend, hibernate or power-off; powers off only when the gap covers the lead time, a shutdown reserve and the minimum power-off time (default 15 min), never while a task runs.
- Sessions: any open user session (local, SSH or other) or a running game blocks power-off, whatever the idle time; logging in is the manual override. After an unexpected power-on, a 15-minute login window.
- Time: waits for NTP sync; UTC only, a timezone in the configuration fails loudly.
- Observability: metrics (runs, durations, power events, skipped runs), structured logs, a decision log with reasons ("next run in 4h, threshold 1h 20m, powering off"), push export (OTLP or log shipping).
- Dry run without root: next run times, planned wake and power-off, and the decisions it would make. Next-run query.
- `check-hardware`: tests RTC wake with a real short wake per supported sleep state.

Out of scope: on-demand wake (Wake-on-LAN, IPMI, smart plugs); other tools do that.

Roadmap: v0.1 is the repository skeleton (CI, lint, release, Go module, systemd unit stub); the program only prints its version. Then, scope open: multi-task cron, skip on overlap, RTC alarm, lead time, minimum power-off time, login window, session and game block, decision log, dry run, next-run query, state file.

## Requirements

- Linux with systemd; firmware with RTC wake and power-on after power loss.
- Encrypted disks: unattended boot, e.g. TPM2 LUKS unlock.
- Go 1.27 or later, to build.

## Installation and Setup

Planned:

1. Firmware: turn on RTC wake and "power on after power outage"; turn off ErP or deep sleep where it blocks RTC wake.
2. Install the `.deb` (Ubuntu and Debian tested) or the Ansible role; a systemd unit starts CronoBot at boot, a separate shutdown service sets the wake time before power-off.
3. Write the YAML configuration. It is read at startup only; an invalid one fails with a clear log message.
4. Run `check-hardware`.

CronoBot starts as root for RTC and power control and drops to each task's user.

## Usage

Only `go build . && ./cronobot --version` so far; see Roadmap in [Features](#features).

## Support

Community, best effort; [open a GitHub issue](../../issues).

## Testing

Unit tests run in CI and locally: `go test -race ./...`. CI also checks `gofmt`, `go vet` and the build.

Planned: clock, RTC, session detection and power control behind interfaces; decision logic unit-tested with simulated time; system tests on a VM in CI; wake and power-off tests on bare-metal machines with real RTC hardware.

## Integration and Deployment

| Workflow                                                            | Trigger                                        | Purpose                                                                      |
|---------------------------------------------------------------------|------------------------------------------------|------------------------------------------------------------------------------|
| [Go](.github/workflows/go.yaml)                                     | Pull request; weekly, Monday 05:37 UTC; manual | Format, vet, build, race tests; required check `Required (Go)`               |
| [MegaLinter](.github/workflows/megalinter.yaml)                     | Pull request                                   | Lint changed files; required check `Required (MegaLinter)`                   |
| [MegaLinter Scheduled](.github/workflows/megalinter-scheduled.yaml) | Weekly, Monday 06:19 UTC; manual               | Lint the whole codebase                                                      |
| [Semantic Release](.github/workflows/semantic-release.yaml)         | Push to `main`                                 | Version, changelog and GitHub release via the shared semantic-release action |

## Contributing

Open a pull request to `main`. Commits follow the [Conventional Commits 1.0.0 specification](https://www.conventionalcommits.org/en/v1.0.0/), from which semantic-release sets versions and the changelog automatically.

## License and Copyright

MIT License: [`LICENSE`](LICENSE)  
Copyright © 2026 Martin Bružina

## References

Prior art: [systemd.timer manual page](https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html), [rtcwake manual page](https://man7.org/linux/man-pages/man8/rtcwake.8.html).

## Stats

| Metric           | Badges                                                                                                                                                                                                                                                                                                                                                                                                                                 |
|------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Commits          | [![Commits total](https://img.shields.io/github/commit-activity/t/bruzit/cronobot?label=commits%20total)](https://github.com/bruzit/cronobot/commits/main)                                                                                                                                                                                                                                                                             |
| Issues           | [![Issues open](https://img.shields.io/github/issues/bruzit/cronobot?label=issues)](https://github.com/bruzit/cronobot/issues) [![Issues total](https://img.shields.io/github/issues-search?query=repo%3Abruzit%2Fcronobot%20is%3Aissue&label=issues%20total)](https://github.com/bruzit/cronobot/issues?q=is%3Aissue)                                                                                                                 |
| Pull requests    | [![Pull requests open, not draft](https://img.shields.io/github/issues-search?query=repo%3Abruzit%2Fcronobot%20is%3Apr%20is%3Aopen%20draft%3Afalse&label=PRs%20open)](https://github.com/bruzit/cronobot/pulls?q=is%3Apr+is%3Aopen+draft%3Afalse) [![Pull requests total](https://img.shields.io/github/issues-search?query=repo%3Abruzit%2Fcronobot%20is%3Apr&label=PRs%20total)](https://github.com/bruzit/cronobot/pulls?q=is%3Apr) |
| Checks on `main` | [![Checks on main](https://img.shields.io/github/check-runs/bruzit/cronobot/main?label=checks%20%28main%29)](https://github.com/bruzit/cronobot/actions?query=branch%3Amain)                                                                                                                                                                                                                                                           |
| Releases         | [![Latest release](https://img.shields.io/github/v/release/bruzit/cronobot)](https://github.com/bruzit/cronobot/releases/latest) [![Commits since latest release](https://img.shields.io/github/commits-since/bruzit/cronobot/latest)](https://github.com/bruzit/cronobot/releases)                                                                                                                                                    |
| Community        | [![Stargazers](https://img.shields.io/github/stars/bruzit/cronobot)](https://github.com/bruzit/cronobot/stargazers) [![Forks](https://img.shields.io/github/forks/bruzit/cronobot)](https://github.com/bruzit/cronobot/forks) [![Contributors](https://img.shields.io/github/contributors/bruzit/cronobot)](https://github.com/bruzit/cronobot/graphs/contributors)                                                                    |
