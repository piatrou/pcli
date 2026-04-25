# External plugins

Any executable named `pcli-<name>` on `PATH` can act as a plugin. The
dispatcher falls through to the exec wrapper when a plugin name is not found
in the built-in registry.

## Discovery

`exec.Discover(name string) (plugin.Plugin, error)` in
`internal/plugin/exec/exec.go`:

1. Looks for `pcli-<name>` via `exec.LookPath`
2. If not found, returns `(nil, nil)` — not an error, just absent
3. Runs `pcli-<name> describe` and parses the JSON response
4. Returns an `execPlugin` wrapper that implements `plugin.Plugin`

Discovery happens on every `Dispatch` call (not cached), so an updated binary
is picked up without restarting pcli.

## Describe protocol

```bash
$ pcli-myname describe
```

Expected stdout (JSON):

```json
{"hooks": ["AfterSync", "BeforeClean"]}
```

Valid hook names: `OnStart`, `OnFinish`, `BeforeSync`, `AfterSync`,
`BeforeUpdate`, `AfterUpdate`, `BeforeCheck`, `AfterCheck`, `BeforeClean`,
`AfterClean`.

Exit code must be 0.

## Execute protocol

```bash
$ pcli-myname execute
```

The binary reads a JSON object from **stdin**:

```json
{
  "hook":         "AfterSync",
  "command":      "sync",
  "project_name": "myapp",
  "project_path": "/home/user/projects/myapp",
  "repository":   "https://github.com/user/myapp",
  "options":      {"key": "value"},
  "dry_run":      false
}
```

It must write a JSON object to **stdout**:

```json
{"error": ""}
```

Set `"error"` to a non-empty string to signal failure. The dispatcher wraps
the message in a Go error and the command reports it as a project error.

Exit code is not inspected — only the `"error"` field matters.

## Writing an external plugin

Minimal shell example (`pcli-notify` that sends a desktop notification):

```sh
#!/bin/sh
set -e

case "$1" in
  describe)
    echo '{"hooks":["OnFinish"]}'
    ;;
  execute)
    input=$(cat)
    name=$(echo "$input" | python3 -c "import sys,json; print(json.load(sys.stdin)['project_name'])")
    osascript -e "display notification \"done\" with title \"$name\""
    echo '{"error":""}'
    ;;
esac
```

Place it on `PATH` as `pcli-notify` (executable), then add `notify` to a
project's `plugins:` list.

## Error handling in the wrapper

`execPlugin.Execute` wraps every failure with the plugin name, so errors
surface as:

```
plugin myname hook AfterSync: exit status 1: <stderr output>
```
