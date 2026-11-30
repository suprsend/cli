# suprsend schema get

Print a schema record (its JSON Schema is under json_schema)

Print one schema record as the API returns it: `slug`, `name`, `description`, `is_enabled` and others, with the JSON Schema itself under `json_schema`. To push it back inline, pass only the `json_schema` value to `schema push --json`, not the whole record. Use --mode to switch between draft and live versions.

```
suprsend schema get [<slug>] [flags]
```

## Examples

```
  # Get a schema by slug (positional)
  suprsend schema get order-placed

  # Get using the flag form
  suprsend schema get --slug order-placed

  # Get the draft version
  suprsend schema get order-placed --mode draft
```

### Tips

- Output defaults to `-o json`; `-o yaml` is also supported. `-o pretty` is not supported for this command and is rejected.

### Options

```
  -h, --help            help for get
  -m, --mode string     Version mode: draft or live (default "live")
  -o, --output string   Output format: json or yaml (default "json")
  -g, --slug string     Schema slug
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

