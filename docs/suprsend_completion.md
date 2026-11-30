## suprsend completion

Generate the autocompletion script for the specified shell

### Synopsis

Generate the autocompletion script for suprsend for the specified shell.
See each sub-command's help for details on how to use the generated script.


### Options

```
  -h, --help   help for completion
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

* [suprsend](suprsend.md)	 - CLI to interact with SuprSend, a Notification Infrastructure
* [suprsend completion bash](suprsend_completion_bash.md)	 - Generate the autocompletion script for bash
* [suprsend completion fish](suprsend_completion_fish.md)	 - Generate the autocompletion script for fish
* [suprsend completion powershell](suprsend_completion_powershell.md)	 - Generate the autocompletion script for powershell
* [suprsend completion zsh](suprsend_completion_zsh.md)	 - Generate the autocompletion script for zsh

