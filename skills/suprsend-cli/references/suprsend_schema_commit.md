# suprsend schema commit

Publish a schema's draft to live

Promote a schema from draft to live mode. Pass the schema slug as a positional argument or via --slug. Once committed, the schema changes become active immediately.

```
suprsend schema commit [<slug>] [flags]
```

## Examples

```
  # Commit a schema to live (positional slug)
  suprsend schema commit order-placed

  # Commit using the flag form
  suprsend schema commit --slug order-placed

  # Commit in the production workspace
  suprsend schema commit order-placed --workspace production
```

### Tips

- Commit is irreversible: it promotes the draft to **live**, and new workflow triggers immediately validate against the new schema.
- After commit, regenerate types with `suprsend generate-types <language>` so consuming code stays in sync with the live schema.
- The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. The result is `committed`, or `unchanged` (exit 0) when the draft already matched live. `--dry-run` makes no API calls: it reports `would-commit` without checking that the schema or the workspace exists.

### Options

```
      --commit-message string   Message describing the changes being committed
  -n, --dry-run                 Report would-commit without calling the API (the slug and the draft are not checked)
  -F, --force                   Skip confirmation prompt
  -h, --help                    help for commit
  -g, --slug string             Schema slug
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

