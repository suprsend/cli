## suprsend profile modify

Change a profile's token, URLs or default workspace

### Synopsis

Change a stored profile's service token, URLs or default workspace. Only the flags you pass are changed. With --name and at least one field it runs without prompts. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.

```
suprsend profile modify [flags]
```

### Options

```
      --base-url string        New base URL (omit to keep the current one)
  -h, --help                   help for modify
      --mgmnt-url string       New management URL (omit to keep the current one)
      --name string            Name of the profile to modify
      --service-token string   New service token (omit to keep the current one)
      --workspace string       Default workspace for commands run with this profile; "" removes it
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

