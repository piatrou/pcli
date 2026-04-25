pcli manages a collection of local projects defined in a YAML config file — clone, update, check, and clean them with a single command.

[![Go](https://img.shields.io/badge/go-1.22+-blue)](https://go.dev) [![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

## Installation

**Go:**

```sh
go install github.com/piatrou/pcli/cmd/pcli@latest
```

**Binary release:**

Download from [GitHub Releases](https://github.com/piatrou/pcli/releases). Prebuilt for linux/darwin/windows on amd64/arm64.

## Quick start

Create `~/.config/pcli.yaml`:

```yaml
global:
  workdir: ~/projects

projects:
  myapp:
    spec:
      repository: https://github.com/you/myapp
```

```sh
pcli sync     # clones myapp into ~/projects/myapp
pcli update   # pulls latest
```

pcli checks `./projects.yaml` first, then `~/.config/pcli.yaml`.

## Config reference

```yaml
global:
  workdir: ~/projects          # base directory for all projects

  project:                     # defaults applied to every project
    plugins: [venv]
    tmp: [.cache]
    options:
      venv_version: "3.12"

  tmp: [node_modules]          # appended to every project's tmp patterns

projects:
  myapp:
    # kind: project            # default; can be omitted
    spec:
      repository: https://github.com/user/myapp
      plugins: [update]
      tmp: [dist]
      options:
        venv_version: "3.12"

  libs:
    kind: directory            # container; does not map to a directory itself
    spec:
      utils:
        kind: project
        spec:
          repository: https://github.com/user/utils
      local-only:
        kind: project          # no repository = managed directory, not a git repo
```

Global defaults are applied first; project `spec` overrides them. Plugin lists are unioned — no duplicates.

## Commands

| Command  | Description                                   |
|----------|-----------------------------------------------|
| `sync`   | Clone repos / create dirs per config          |
| `update` | Pull latest on all repos                      |
| `check`  | Report repos with uncommitted changes         |
| `clean`  | Delete files matching `tmp` patterns          |
| `add`    | Add a project to the config and clone it      |

### sync

```sh
pcli sync [--dry-run]
```

Clones repos that do not exist locally. Creates directories for projects without a `repository`. Skips repos that already exist with the correct remote URL. Prompts on remote URL mismatch — use `-s` to always skip or `-o` to always overwrite.

### update

```sh
pcli update [--dry-run]
```

Pulls the current branch on each repo. Skips repos with uncommitted changes (use `-o` to pull anyway). Skips projects without a `repository`. Prints a summary of updated and skipped projects.

### check

```sh
pcli check [--quiet]
```

Prints repos with uncommitted changes. `--quiet` prints only the path — useful for scripting:

```sh
pcli check -q | xargs -I{} code {}
```

### clean

```sh
pcli clean [--dry-run] [--safe]
```

Removes files and directories matching the `tmp` patterns in config. `--safe` prompts before each deletion. Plugins may extend this behavior (e.g. `venv_clean: true` removes the venv directory).

### add

```sh
pcli add <git_url> --name <name> [--no-clone]
```

Inserts the project into the config file (writes the file in place) and clones the repo. `--name` accepts a slash-separated path to nest the project under a directory entry:

```sh
pcli add https://github.com/user/utils --name libs/utils
```

`--no-clone` adds to config only without cloning.

## Global flags

| Flag                        | Short | Description                                          |
|-----------------------------|-------|------------------------------------------------------|
| `--verbose`                 | `-v`  | Increase verbosity (repeat for more: `-vv`)          |
| `--filter <regex>`          | `-f`  | Filter projects by name regex, OR-match, repeatable  |
| `--skip`                    | `-s`  | Always skip on conflict                              |
| `--overwrite`               | `-o`  | Always overwrite on conflict                         |
| `--include-plugins <name>`  | `-p`  | Add a plugin for this run                            |
| `--exclude-plugins <name>`  |       | Disable a plugin for this run                        |

`--skip` and `--overwrite` are mutually exclusive.

```sh
pcli update -f api -f worker   # update only projects whose name matches "api" or "worker"
```

## Plugins

### Built-in plugins

| Plugin       | Hooks                   | Notes                                              |
|--------------|-------------------------|----------------------------------------------------|
| `venv`       | AfterSync, AfterClean   | Creates Python venv; pip-installs requirements.txt |
| `update`     | AfterSync               | Pulls latest after sync                            |
| `mac_notify` | OnFinish                | macOS notification on completion; always on        |

`mac_notify` is always active on macOS and requires no config — it is a no-op on other platforms.

`venv` and `update` must appear in a project's `plugins:` list to take effect.

**venv options:**

```yaml
projects:
  myapp:
    spec:
      plugins: [venv]
      options:
        venv_name: venv          # default
        venv_version: "3.12"     # require a specific Python version
        venv_clean: true         # remove venv on `pcli clean`
```

If `requirements.txt` exists in the project root, `pip install -r requirements.txt` runs automatically after venv creation.

**update plugin:** adding it to a project causes `pcli sync` to also pull the latest — equivalent to running `pcli sync` followed by `pcli update` for that project.

### External plugins

Any executable named `pcli-<name>` on `PATH` is auto-discovered when `<name>` appears in a project's `plugins:` list.

**Describe protocol** — `pcli-<name> describe` must print JSON:

```json
{"hooks": ["AfterSync"]}
```

**Execute protocol** — `pcli-<name> execute` reads JSON from stdin and must print JSON to stdout:

```json
// stdin
{
  "hook": "AfterSync",
  "command": "sync",
  "project_name": "myapp",
  "project_path": "/home/user/projects/myapp",
  "repository": "https://github.com/user/myapp",
  "options": {"key": "value"},
  "dry_run": false
}

// stdout
{"error": ""}
```

Set `"error"` to a non-empty string to signal failure. Available hooks:

`OnStart` `OnFinish` `BeforeSync` `AfterSync` `BeforeUpdate` `AfterUpdate` `BeforeCheck` `AfterCheck` `BeforeClean` `AfterClean`

## Recipes

```sh
# Preview what clean would remove
pcli clean --dry-run

# Open all dirty repos in VS Code
pcli check -q | xargs -I{} code {}

# Sync only a subset of projects
pcli sync -f api -f worker

# Add a project without cloning
pcli add https://github.com/you/repo --name group/repo --no-clone

# Enable a plugin for a single run without editing config
pcli sync -p venv -f myproject

# Run update on everything, overriding dirty-repo protection
pcli update --overwrite
```
