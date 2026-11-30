# suprsend profile

Manage saved profiles (service token, API URLs, default workspace)

Manage the profiles stored in the config file (`$HOME/.suprsend.yaml`, or --config): each holds a service token, the API URLs and an optional default workspace. Optional: `SUPRSEND_SERVICE_TOKEN` alone is enough for one account, and when set it (and `SUPRSEND_BASE_URL` / `SUPRSEND_MGMNT_URL`) overrides the profile's values. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account. Not required for SaaS users.

```
suprsend profile [flags]
```

### Options

```
  -h, --help   help for profile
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

