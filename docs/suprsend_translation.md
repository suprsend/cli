## suprsend translation

Manage template translation files

### Synopsis

Manage template translation files (for preference category translations use `category translation`). Subcommands let you list, print one, pull to local files, push from local files (as drafts), and commit the drafts to live.

```
suprsend translation [flags]
```

### Examples

```
  suprsend translation list
  suprsend translation get candidate.es.json
  suprsend translation pull --dir ./suprsend/translations
  suprsend translation push --commit
```

### Options

```
  -h, --help               help for translation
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
* [suprsend translation commit](suprsend_translation_commit.md)	 - Publish all draft template translation changes to live
* [suprsend translation get](suprsend_translation_get.md)	 - Print one template translation file (strings are under content)
* [suprsend translation list](suprsend_translation_list.md)	 - List the template translation files in a workspace
* [suprsend translation pull](suprsend_translation_pull.md)	 - Download template translation files to a local directory
* [suprsend translation push](suprsend_translation_push.md)	 - Upload template translation files to a workspace as drafts (--commit to go live)

