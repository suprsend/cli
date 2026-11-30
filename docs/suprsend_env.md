## suprsend env

Show the environment variables the CLI reads and the settings in use

### Synopsis

Print the environment variables suprsend reads and what each one does. For the
service token, URLs, profile, colour and proxy rows, "value" is the setting in
use and "source" says where it came from (env, flag, profile, active_profile, default),
so a value can be shown although the variable itself is not set. The token is
redacted. For the workspace a command will use, run "suprsend whoami".

```
suprsend env [flags]
```

### Examples

```
  suprsend env
```

### Options

```
  -h, --help            help for env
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
```

### SEE ALSO

* [suprsend](suprsend.md)	 - CLI to interact with SuprSend, a Notification Infrastructure

