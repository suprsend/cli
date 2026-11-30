## suprsend profile use

Set the active profile

### Synopsis

Set the active profile in the configs. Pass the profile name as a positional argument or with --name; without either, the command prompts for a name (or fails when stdin is not a TTY). Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.

```
suprsend profile use [<name>] [flags]
```

### Examples

```
  # Make the "byoc" profile active
  suprsend profile use byoc

  # Same, with the flag
  suprsend profile use --name byoc
```

### Options

```
  -h, --help          help for use
      --name string   Profile name to set as active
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
```

### SEE ALSO

* [suprsend profile](suprsend_profile.md)	 - Manage saved profiles (service token, API URLs, default workspace)

