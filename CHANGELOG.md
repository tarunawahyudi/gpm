# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Profile management: `gpm add`/`new`, `gpm list`/`ls`, `gpm show`,
  `gpm edit`, `gpm remove`/`rm`, `gpm rename`, `gpm import`, backed by
  `~/.config/gpm/profiles.toml` (`%APPDATA%\gpm\profiles.toml` on Windows).
- Profile activation: `gpm use`/`u` (local/global scope), `gpm current`/`c`
  (reports whether the effective identity came from local, global, or an
  includeIf), `gpm whoami`, `gpm unset`.
- Auto-switching: `gpm auto <path> <profile>`, `gpm auto list`,
  `gpm auto remove`, `gpm sync` — generates a managed `includeIf` block in
  `~/.gitconfig` plus one gitconfig file per profile.
- Guard: `gpm guard install`/`uninstall`/`status` and `gpm check` — a
  pre-commit/pre-push hook pair (chained after any previously-active
  `core.hooksPath` or repo-local hook) that blocks commits/pushes when the
  effective identity doesn't match the profile configured for the remote
  host.
- Utilities: `gpm doctor` (git version, profiles.toml integrity, includeIf
  sync state, SSH key permissions, guard status), `gpm completion`
  (bash/zsh/fish/powershell), `gpm version`.
- `--json` output on every read command; `--force`/`-f` to skip
  confirmation on destructive commands; `NO_COLOR`/non-TTY-aware output.
- Interactive prompts (`gpm add`, `gpm edit`, `gpm import`) ask one field at
  a time over plain stdin (no raw-mode TUI), so behavior is identical
  across terminals and operating systems.
- GoReleaser + GitHub Actions pipeline (`ci.yml` lint, `release.yml` on
  `v*` tags) targeting darwin/linux (amd64+arm64) and windows/amd64, with
  `.deb`/`.rpm` packaging.

[Unreleased]: https://github.com/tarunawahyudi/gpm/commits/main
