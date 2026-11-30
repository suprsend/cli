## suprsend template

Manage templates

### Synopsis

Manage notification templates. Templates define the content and structure of notifications across channels (email, SMS, push, in-app, etc.). Subcommands let you list, print one, pull to local files, push from local files (as drafts), and commit a draft to live.

```
suprsend template [flags]
```

### Examples

```
  suprsend template list
  suprsend template get welcome-email
  suprsend template pull --dir ./suprsend/templates
  suprsend template push welcome-email --commit
```

### Options

```
  -h, --help               help for template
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
* [suprsend template commit](suprsend_template_commit.md)	 - Publish a template's draft to live
* [suprsend template get](suprsend_template_get.md)	 - Print a template's fields, variants and mock data
* [suprsend template list](suprsend_template_list.md)	 - List templates for a workspace
* [suprsend template pull](suprsend_template_pull.md)	 - Download templates and their variants from a workspace to local files
* [suprsend template push](suprsend_template_push.md)	 - Upload local template files to a workspace as drafts (--commit to go live)

