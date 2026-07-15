# gpm — Git Profile Manager

*Stop committing as the wrong person.*

[![CI](https://github.com/tarunawahyudi/gpm/actions/workflows/ci.yml/badge.svg)](https://github.com/tarunawahyudi/gpm/actions/workflows/ci.yml)
[![Release](https://github.com/tarunawahyudi/gpm/actions/workflows/release.yml/badge.svg)](https://github.com/tarunawahyudi/gpm/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Reference](https://img.shields.io/badge/go-1.23%2B-00ADD8)](go.mod)

`gpm` is a cross-platform CLI for managing multiple git identities (name,
email, SSH key, GPG key) on a single machine. Create profiles, switch
between them with one command, auto-switch per directory, and block pushes
made with the wrong identity before they ever leave your machine.

## Demo

```console
$ gpm add kantor --name "Taruna W" --email taruna@ktr.co.id \
    --ssh-key ~/.ssh/id_ed25519_kantor --host gitlab.ktr.co.id
Created profile "kantor" (Taruna W <taruna@ktr.co.id>)

$ gpm auto ~/work kantor
Repos under /Users/taruna/work will now use profile "kantor"

$ cd ~/work/some-repo && gpm current
Active profile: kantor
Identity:       Taruna W <taruna@ktr.co.id>
Source:         conditional include (~/.config/gpm/kantor.gitconfig)
```

*(An animated asciinema/GIF walkthrough will be linked here once recorded.)*

## Why

If you use one machine for a day job, freelance clients, and personal open
source, you've shipped a commit under the wrong name and email at least
once — or worse, pushed to a client's private GitLab using your personal
GitHub SSH key. `git config user.email` works, but it's manual, per-repo,
and easy to forget. `gpm` makes the correct identity the path of least
resistance:

- **One command to switch** — `gpm use <profile>` instead of remembering
  three separate `git config` invocations.
- **Auto-switching by directory** — repos under `~/work` always use your
  work identity, with no per-repo setup.
- **A guard that actually blocks mistakes** — a pre-commit/pre-push hook
  compares your effective identity against the remote host and refuses to
  let a mismatched commit or push through.
- **Nothing exotic to store** — profiles.toml never holds a private key,
  token, or password, only a path to an SSH key you already manage.

## Install

> `gpm` ships a GoReleaser + GitHub Actions release pipeline
> (`.goreleaser.yaml`, `.github/workflows/release.yml`) that publishes to
> every channel below on each `v*` tag. Until the first tag is cut and the
> Homebrew tap / Scoop bucket repos exist, build from source (last option)
> or use `go install`.

| Channel | Command |
|---|---|
| Homebrew (macOS/Linux) | `brew install tarunawahyudi/tap/gpm` |
| Scoop (Windows) | `scoop bucket add tarunawahyudi https://github.com/tarunawahyudi/scoop-bucket`<br>`scoop install gpm` |
| GitHub Releases | Download a binary from [Releases](https://github.com/tarunawahyudi/gpm/releases), or:<br>`curl -fsSL https://github.com/tarunawahyudi/gpm/releases/latest/download/install.sh \| sh` |
| Debian/Ubuntu (`.deb`) | Download the `.deb` from Releases, then `sudo dpkg -i gpm_*.deb` |
| Fedora/RHEL (`.rpm`) | Download the `.rpm` from Releases, then `sudo rpm -i gpm_*.rpm` |
| Go toolchain | `go install github.com/tarunawahyudi/gpm/cmd/gpm@latest` |
| From source | `git clone https://github.com/tarunawahyudi/gpm && cd gpm && go build -o gpm ./cmd/gpm` |

## Quick Start

Five steps from zero to identities that switch themselves:

```bash
# 1. See what git already knows about you and turn it into a profile
gpm import

# 2. Create your other identity
gpm add kantor --name "Taruna W" --email taruna@ktr.co.id \
  --ssh-key ~/.ssh/id_ed25519_kantor --host gitlab.ktr.co.id

# 3. Tell gpm which directories belong to which identity
gpm auto ~/work kantor
gpm auto ~/projects pribadi

# 4. Turn on the guard so a mismatched push is blocked, not shipped
gpm guard install

# 5. Done — new repos under ~/work or ~/projects pick up the right
#    identity automatically. To override in one specific repo:
gpm use pribadi
```

## Command Reference

### Profile management

| Command | Alias | Description |
|---|---|---|
| `gpm add [name]` | `new` | Interactive wizard, or non-interactive with `--name --email --ssh-key --gpg-key --host --description` |
| `gpm list` | `ls` | Table of all profiles; `*` marks the active one. `--json` supported |
| `gpm show <name>` | | Full details of one profile |
| `gpm edit <name>` | | Edit interactively, or pass the same flags as `add` |
| `gpm remove <name>` | `rm` | Delete a profile and any rules pointing at it. Asks for confirmation unless `--force`/`-f` |
| `gpm rename <old> <new>` | | Rename a profile (updates its rules too) |
| `gpm import` | | Detect identities already in your gitconfig and offer to save them as profiles |

```bash
gpm add pribadi --name tarunawahyudi --email taruna@gmail.com --host github.com
gpm show pribadi --json
gpm rm kantor --force
```

### Using a profile

| Command | Alias | Description |
|---|---|---|
| `gpm use <name>` | `u` | Make a profile active. `--global` / `--local` pick the scope explicitly |
| `gpm current` | `c` | Effective profile in the current directory, and where it came from (local/include/global) |
| `gpm whoami` | | Print `name <email>` for the effective identity |
| `gpm unset` | | Remove the local identity for the current repo |

```bash
gpm use kantor           # local scope inside a repo, global scope outside one
gpm use pribadi --global
gpm current --json
```

### Auto-switching

| Command | Description |
|---|---|
| `gpm auto <path> <profile>` | Any repo under `<path>` uses `<profile>` |
| `gpm auto list` | List all rules |
| `gpm auto remove <path>` | Delete a rule |
| `gpm sync` | Regenerate the includeIf block from `profiles.toml` (run after editing the file by hand) |

```bash
gpm auto ~/work kantor
gpm auto list --json
gpm auto remove ~/work --force
```

### Guard

| Command | Description |
|---|---|
| `gpm guard install` | Install the pre-commit/pre-push guard hooks |
| `gpm guard uninstall` | Remove them and restore git's default hook behavior |
| `gpm guard status` | Show whether the guard is active |
| `gpm check` | Check the current repo's identity against its remote(s) right now |

```bash
gpm guard install
gpm check
gpm guard uninstall --force
```

### Utilities

| Command | Description |
|---|---|
| `gpm doctor` | Diagnose git version, config integrity, includeIf sync, SSH key permissions, hooks |
| `gpm completion <bash\|zsh\|fish\|powershell>` | Shell completion script |
| `gpm version` | Print the build version |

```bash
gpm doctor --json
gpm completion zsh > "${fpath[1]}/_gpm"
```

Every command also has `--help` with runnable examples.

## How it works

- **Manual switching** (`gpm use`) writes directly via `git config`: local
  scope when you're inside a repo, global scope otherwise. It sets
  `user.name`, `user.email`, and (when configured) `user.signingkey` /
  `core.sshCommand`.
- **Auto-switching** (`gpm auto`, `gpm sync`) generates a
  [`includeIf "gitdir:…"`](https://git-scm.com/docs/git-config#_conditional_includes)
  block in `~/.gitconfig`, one entry per rule, each pointing at a
  per-profile file (`~/.config/gpm/<profile>.gitconfig`) that carries that
  profile's `user.name`, `user.email`, `user.signingkey`, and
  `core.sshCommand = "ssh -i <key> -o IdentitiesOnly=yes"`. `~/.ssh/config`
  is never touched.
- **Managed block** — every write gpm makes to `~/.gitconfig` is wrapped in
  a marker comment:
  ```
  # >>> gpm managed block - DO NOT EDIT >>>
  ...
  # <<< gpm managed block <<<
  ```
  Only the content between these markers is ever replaced; everything else
  in your gitconfig is left exactly as it was.
- **Guard** — `gpm guard install` points the global `core.hooksPath` at a
  gpm-managed hooks directory containing `pre-commit` and `pre-push`
  scripts. Each one calls back into `gpm` to compare your effective
  `user.email` against the `hosts` list of the profile that matches the
  repo's remote URL; on a mismatch it blocks the operation with a message
  telling you exactly which command fixes it (`gpm use <profile>`). If a
  different `core.hooksPath` (or a repo-local hook) was already in place,
  gpm chains to it after its own check runs, so existing hooks keep working.

## FAQ & Troubleshooting

**"`gpm current` says no profile matched, but I do have an identity set."**
The effective `user.email` doesn't match any profile's `email`. Run
`gpm import` to turn that identity into a profile, or `gpm edit` an
existing profile to that email.

**"My push wasn't blocked even though the identity looks wrong."**
Run `gpm guard status` — the guard only runs once installed
(`gpm guard install`). Also check `gpm doctor`, which flags a stale or
missing hooks install.

**"I use a tool (husky, pre-commit, lint-staged) that also sets
`core.hooksPath`."** `gpm guard install` detects the previously active
`core.hooksPath` and bakes it into the generated hook scripts, so your
existing hooks still run — chained after gpm's own check. See "How it
works" above.

**"Why isn't my SSH key permission warning going away?"** `gpm doctor`
flags any profile's SSH key with a mode other than `600`. Fix with
`chmod 600 <path-to-key>`.

**How do I uninstall cleanly?**
```bash
gpm guard uninstall      # removes hooks, unsets core.hooksPath
rm -rf ~/.config/gpm     # removes profiles.toml and generated gitconfigs
```
Then open `~/.gitconfig` and delete the block between
`# >>> gpm managed block - DO NOT EDIT >>>` and
`# <<< gpm managed block <<<` if it's still there (it's a no-op if the
files it points to are already gone, but removing it keeps the file tidy).
Nothing gpm writes lives outside `~/.config/gpm/*`, the managed block in
`~/.gitconfig`, and the hooks directory — there is no other residue.

**Does gpm ever touch my private keys or send anything over the network?**
No. `gpm` never reads or stores private keys, tokens, or passwords — only
a path to an SSH key you already manage — and it makes no network calls.

## License

[MIT](LICENSE)
