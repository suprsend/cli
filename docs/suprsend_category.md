## suprsend category

Manage preference categories

### Synopsis

Manage notification preference categories. Categories organize notification preferences into a hierarchy of root categories, sections, and individual preference items.

```
suprsend category [flags]
```

### Examples

```
  suprsend category list
  suprsend category pull --dir ./suprsend/preference_categories
  suprsend category push --commit
```

### Options

```
  -h, --help               help for category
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
* [suprsend category commit](suprsend_category_commit.md)	 - Publish the workspace's draft preference categories to live
* [suprsend category list](suprsend_category_list.md)	 - List the preference categories in a workspace, one row per category
* [suprsend category pull](suprsend_category_pull.md)	 - Download preference categories and their translations to local files
* [suprsend category push](suprsend_category_push.md)	 - Replace a workspace's draft preference categories with the local file (--commit to go live)
* [suprsend category translation](suprsend_category_translation.md)	 - Manage preference category translations

