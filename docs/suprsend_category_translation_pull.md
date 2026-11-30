## suprsend category translation pull

Download preference category translations, one file per locale

### Synopsis

Download preference category translations from a workspace to local JSON files. Creates one file per locale (e.g., es.json, fr.json) directly in the output directory (default `./suprsend/preference_categories/translations`), overwriting existing files.

```
suprsend category translation pull [flags]
```

### Examples

```
  # Pull all locale translations (always pass --dir in scripts and agent shells:
  # without it, and with no default directory yet, the command exits 64)
  suprsend category translation pull --dir ./suprsend/preference_categories/translations

  # Pull to a custom directory (locale files are written directly into it)
  suprsend category translation pull --dir ./my-categories/translations

  # Pull in the production workspace
  suprsend category translation pull --dir ./suprsend/preference_categories/translations --workspace production
```

### Options

```
  -d, --dir string   Directory to save translation files to (default: suprsend/preference_categories/translations)
  -F, --force        Skip directory confirmation prompt, use default path
  -h, --help         help for pull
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

* [suprsend category translation](suprsend_category_translation.md)	 - Manage preference category translations

