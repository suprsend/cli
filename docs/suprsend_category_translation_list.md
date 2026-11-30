## suprsend category translation list

List the locales that have preference category translations

### Synopsis

List available translation locales for preference categories in a workspace. Returns the locale codes that have translations configured.

```
suprsend category translation list [flags]
```

### Examples

```
  # List available translation locales
  suprsend category translation list

  # List with JSON output
  suprsend category translation list --output json

  # List in the production workspace
  suprsend category translation list --workspace production
```

### Options

```
  -h, --help   help for list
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

### SEE ALSO

* [suprsend category translation](suprsend_category_translation.md)	 - Manage preference category translations

