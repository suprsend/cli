# suprsend workflow list

List workflows for a workspace

List the workflows in a workspace: all of them unless --limit is given. Returns each workflow's slug, name, description, is_enabled, status, category and tags. Use --mode to switch between draft and live versions.

```
suprsend workflow list [flags]
```

## Examples

```
  # List all workflows (live mode)
  suprsend workflow list

  # List draft workflows
  suprsend workflow list --mode draft

  # Paginate with JSON output
  suprsend workflow list --limit 50 --offset 50 --output json
```

### Tips

- Use `-o json` for machine-readable JSON output, `-o yaml` for YAML. Default `-o pretty` outputs a human-friendly table.

### Options

```
  -h, --help            help for list
  -l, --limit int       Maximum number of workflows to return (default: all)
  -m, --mode string     Version mode: draft or live (default "live")
      --offset int      Number of workflows to skip for pagination
  -o, --output string   Output format: pretty, json, or yaml (default "pretty")
```

### Options inherited from parent commands

```
      --config string          config file (default: $HOME/.suprsend.yaml)
      --no-color               Disable color output (default: $NO_COLOR)
      --profile name           Profile to use, by name (default: $SUPRSEND_PROFILE, else the config file's active profile). $SUPRSEND_SERVICE_TOKEN, $SUPRSEND_MGMNT_URL and $SUPRSEND_BASE_URL, when set, still override the profile's values
  -q, --quiet                  Suppress info and warning output (results and errors are still shown)
  -s, --service-token string   Service token (default: $SUPRSEND_SERVICE_TOKEN, else the profile's)
  -v, --verbosity string       Log level (debug, info, warn, error, fatal, panic). When stderr is not a terminal or with -o json, log lines are dropped unless this flag is passed (default "info")
  -w, --workspace string       Workspace slug, e.g. staging or production (default: $SUPRSEND_WORKSPACE, else the profile's workspace, else staging)
```

