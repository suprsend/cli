## suprsend workflow commit

Publish a workflow's draft to live

### Synopsis

Promote a workflow from draft to live mode. Pass the workflow slug as a positional argument or via --slug. Once committed, the workflow changes become active immediately.

```
suprsend workflow commit [<slug>] [flags]
```

### Examples

```
  # Commit a workflow to live (positional slug)
  suprsend workflow commit welcome

  # Commit using the flag form
  suprsend workflow commit --slug welcome

  # Dry run: echo what the command would do, without calling the API
  suprsend workflow commit welcome --dry-run
```

### Options

```
      --commit-message string   Message describing the changes being committed
  -n, --dry-run                 Report would-commit without calling the API (the slug and the draft are not checked)
  -F, --force                   Skip confirmation prompt
  -h, --help                    help for commit
  -g, --slug string             Workflow slug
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

