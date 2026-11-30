# suprsend translation commit

Publish all draft template translation changes to live

Promote template translation changes from draft to live mode. Publishes every pending draft translation file in the workspace at once; there is no per-file commit.

```
suprsend translation commit [flags]
```

## Examples

```
  # Commit all pending translation changes to live
  suprsend translation commit

  # Commit in the production workspace
  suprsend translation commit --workspace production

  # Dry run: echo what the command would do, without calling the API
  suprsend translation commit --dry-run
```

### Tips

- The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. The result is `committed`, or `unchanged` (exit 0) when nothing was pending. `--dry-run` makes no API calls: it reports `would-commit` without checking the workspace or whether anything is pending.

### Options

```
      --commit-message string   Message describing the changes being committed
  -n, --dry-run                 Report would-commit without calling the API
  -F, --force                   Skip confirmation prompt
  -h, --help                    help for commit
```

### Options inherited from parent commands

```
      --config string          config file (default: $HOME/.suprsend.yaml)
      --no-color               Disable color output (default: $NO_COLOR)
  -o, --output string          Output format: pretty, json, or yaml (default "pretty")
      --profile name           Profile to use, by name (default: $SUPRSEND_PROFILE, else the config file's active profile). $SUPRSEND_SERVICE_TOKEN, $SUPRSEND_MGMNT_URL and $SUPRSEND_BASE_URL, when set, still override the profile's values
  -q, --quiet                  Suppress info and warning output (results and errors are still shown)
  -s, --service-token string   Service token (default: $SUPRSEND_SERVICE_TOKEN, else the profile's)
  -v, --verbosity string       Log level (debug, info, warn, error, fatal, panic). When stderr is not a terminal or with -o json, log lines are dropped unless this flag is passed (default "info")
  -w, --workspace string       Workspace slug, e.g. staging or production (default: $SUPRSEND_WORKSPACE, else the profile's workspace, else staging)
```

