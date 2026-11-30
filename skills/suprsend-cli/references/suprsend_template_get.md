# suprsend template get

Print a template's fields, variants and mock data

Print one template: `slug`, `name`, `description`, `tags`, `enabled_channels`, every variant (with its content inline) and `mock_data`. Variant order is not included, and the output is one object, not the directory layout that `template push` reads: use `template pull` to get files you can edit and push. Use --mode to switch between draft and live versions.

```
suprsend template get [<slug>] [flags]
```

## Examples

```
  # Get a template by slug (positional)
  suprsend template get welcome-email

  # Get using the flag form
  suprsend template get --slug welcome-email

  # Get the draft version
  suprsend template get welcome-email --mode draft
```

### Tips

- Use `-o json` for machine-readable JSON output, `-o yaml` for YAML. Default `-o json` outputs the template's fields, its variants and its mock data as one object.

### Options

```
  -h, --help            help for get
  -m, --mode string     Version mode: draft or live (default "live")
  -o, --output string   Output format: json, yaml, or pretty (default "json")
  -g, --slug string     Template slug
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

