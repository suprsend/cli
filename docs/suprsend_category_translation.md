## suprsend category translation

Manage preference category translations

### Synopsis

Manage preference category translations. List available translation locales, pull translations from a workspace to local files, or push local translation files back to a workspace.

```
suprsend category translation [flags]
```

### Examples

```
  suprsend category translation list
  suprsend category translation pull --dir ./suprsend/preference_categories/translations
  suprsend category translation push --locale es
```

### Options

```
  -h, --help   help for translation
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

* [suprsend category](suprsend_category.md)	 - Manage preference categories
* [suprsend category translation list](suprsend_category_translation_list.md)	 - List the locales that have preference category translations
* [suprsend category translation pull](suprsend_category_translation_pull.md)	 - Download preference category translations, one file per locale
* [suprsend category translation push](suprsend_category_translation_push.md)	 - Upload preference category translations (they go live at once)

