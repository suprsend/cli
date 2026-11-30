# suprsend workflow get

Print a workflow's definition

Print one workflow's definition as the API returns it: the same object `workflow pull` writes to `workflow.json` (its nodes are under `tree.nodes`). Use --mode to switch between draft and live versions.

```
suprsend workflow get [<slug>] [flags]
```

## Examples

```
  # Get a workflow by slug (positional)
  suprsend workflow get welcome

  # Get using the flag form
  suprsend workflow get --slug welcome

  # Get the draft version
  suprsend workflow get welcome --mode draft
```

### Tips

- Output defaults to `-o json` (the full workflow definition); `-o yaml` is also supported. `-o pretty` is not supported for this command and is rejected.

### Options

```
  -h, --help            help for get
  -m, --mode string     Version mode: draft or live (default "live")
  -o, --output string   Output format: json or yaml (default "json")
  -g, --slug string     Workflow slug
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

