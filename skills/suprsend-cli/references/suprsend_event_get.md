# suprsend event get

Print an event by its name

Print one event by its name (the `name` field in `event.json`, e.g. `ORDER_RECEIVED`; events have no separate slug, and `--slug` takes the name too). Returns the event's name, description and linked payload schema.

```
suprsend event get [<slug>] [flags]
```

## Examples

```
  # Get a specific event by name
  suprsend event get ORDER_RECEIVED

  # Get using the flag form
  suprsend event get --slug ORDER_RECEIVED

  # Get from a specific workspace
  suprsend event get ORDER_RECEIVED --workspace production
```

### Tips

- Output defaults to `-o json`; `-o yaml` is also supported. `-o pretty` is not supported for this command and is rejected.

### Options

```
  -h, --help            help for get
  -o, --output string   Output format: json or yaml (default "json")
  -g, --slug string     Event name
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

