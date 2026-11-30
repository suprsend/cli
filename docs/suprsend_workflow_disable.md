## suprsend workflow disable

Disable a workflow

### Synopsis

Disable a workflow so it stops running when triggered. It takes effect at once, with no draft or commit step. Pass the workflow slug as a positional argument or via --slug.

```
suprsend workflow disable [<slug>] [flags]
```

### Examples

```
  # Disable a workflow (prompts for confirmation in an interactive terminal;
  # when stdin is not a TTY, e.g. CI or an agent shell, it disables without asking)
  suprsend workflow disable welcome

  # Disable without confirmation prompt
  suprsend workflow disable welcome --force

  # Dry run: echo what the command would do, without calling the API
  suprsend workflow disable welcome --dry-run
```

### Options

```
  -n, --dry-run       Report would-disable without calling the API (the slug is not checked)
  -F, --force         Skip confirmation prompt
  -h, --help          help for disable
  -g, --slug string   Workflow slug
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

* [suprsend workflow](suprsend_workflow.md)	 - Manage workflows

