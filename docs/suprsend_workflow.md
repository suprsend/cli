## suprsend workflow

Manage workflows

### Synopsis

Manage workflows. Subcommands let you list, get details, pull to local files, push from local files (as drafts), commit a draft to live, and enable/disable workflows in a workspace.

```
suprsend workflow [flags]
```

### Examples

```
  suprsend workflow list
  suprsend workflow get welcome
  suprsend workflow pull --dir ./suprsend/workflows
  suprsend workflow push welcome --commit
```

### Options

```
  -h, --help               help for workflow
  -w, --workspace string   Workspace slug, e.g. staging or production (default: $SUPRSEND_WORKSPACE, else the profile's workspace, else staging)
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
* [suprsend workflow commit](suprsend_workflow_commit.md)	 - Publish a workflow's draft to live
* [suprsend workflow disable](suprsend_workflow_disable.md)	 - Disable a workflow
* [suprsend workflow enable](suprsend_workflow_enable.md)	 - Enable a workflow
* [suprsend workflow get](suprsend_workflow_get.md)	 - Print a workflow's definition
* [suprsend workflow list](suprsend_workflow_list.md)	 - List workflows for a workspace
* [suprsend workflow pull](suprsend_workflow_pull.md)	 - Download workflows from a workspace to local files
* [suprsend workflow push](suprsend_workflow_push.md)	 - Upload local workflow files to a workspace as drafts (--commit to go live)

