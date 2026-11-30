## suprsend profile add

Add a profile (service token, API URLs, default workspace)

### Synopsis

Add a profile (service token, API URLs and an optional default workspace) to the config file. With --name and --service-token it runs without prompts, and replaces a profile of the same name. Only the first profile added becomes the active one: for a later one run `suprsend profile use <name>` or pass --profile. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.

```
suprsend profile add [flags]
```

### Options

```
      --base-url string        Base URL (default: https://hub.suprsend.com/)
  -h, --help                   help for add
      --mgmnt-url string       Management URL (default: https://management-api.suprsend.com/)
      --name string            Name of the profile (required)
      --service-token string   Service token (required)
      --workspace string       Default workspace for commands run with this profile (used when -w and SUPRSEND_WORKSPACE are not set)
```

### Options inherited from parent commands

```
      --config string      config file (default: $HOME/.suprsend.yaml)
      --no-color           Disable color output (default: $NO_COLOR)
  -o, --output string      Output format: pretty, json, or yaml (default "pretty")
      --profile name       Profile to use, by name (default: $SUPRSEND_PROFILE, else the config file's active profile). $SUPRSEND_SERVICE_TOKEN, $SUPRSEND_MGMNT_URL and $SUPRSEND_BASE_URL, when set, still override the profile's values
  -q, --quiet              Suppress info and warning output (results and errors are still shown)
  -v, --verbosity string   Log level (debug, info, warn, error, fatal, panic). When stderr is not a terminal or with -o json, log lines are dropped unless this flag is passed (default "info")
```

### SEE ALSO

* [suprsend profile](suprsend_profile.md)	 - Manage saved profiles (service token, API URLs, default workspace)

