# suprsend translation get

Print one template translation file (strings are under content)

Retrieve a single template translation from a workspace by filename. Pass the filename as a positional argument or via --slug. Returns an object with `locale`, `filename`, `version_no`, `version_status`, `action` and `content`; the localized strings are under `content`, so a file to push must hold only that value, not the whole object. Use --mode to switch between draft and live versions.

```
suprsend translation get [<filename>] [flags]
```

## Examples

```
  # Get a translation by filename (positional)
  suprsend translation get candidate.es.json

  # Get using the flag form
  suprsend translation get --slug candidate.es.json

  # Get from draft mode
  suprsend translation get candidate.es.json --mode draft

  # Get with YAML output
  suprsend translation get candidate.es.json --output yaml
```

### Tips

- Output defaults to `-o json`; `-o yaml` is also supported. `-o pretty` is not supported for this command and is rejected.

### Options

```
  -h, --help            help for get
  -m, --mode string     Version mode: draft or live (default "live")
  -o, --output string   Output format: json or yaml (default "json")
  -g, --slug string     Translation filename, e.g. candidate.es.json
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

