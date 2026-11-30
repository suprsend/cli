## suprsend category translation push

Upload preference category translations (they go live at once)

### Synopsis

Upload local preference category translation files to a workspace. Reads {locale}.json files directly from the input directory (default `./suprsend/preference_categories/translations`). English (en.json) is never pushed, since the API rejects pushes to the source-of-truth locale: it is reported `skipped` when other locales are pushed, and when it is the only file, or with `--locale en`, the command exits 64. Translations have no draft state: pushed files take effect immediately. Use --locale to push a single locale, or omit to push all.

```
suprsend category translation push [flags]
```

### Examples

```
  # Push all locale translations from default directory
  suprsend category translation push

  # Push a specific locale only
  suprsend category translation push --locale es

  # Push from a custom directory (the directory that contains the locale files)
  suprsend category translation push --dir ./my-categories/translations

  # Dry run: see which locales differ from the workspace, without changing anything
  suprsend category translation push --dry-run
```

### Options

```
  -d, --dir string      Directory containing translation JSON files (default: suprsend/preference_categories/translations)
  -n, --dry-run         Compare each locale with the workspace and report what a real push would do, without changing anything (reads only)
  -h, --help            help for push
      --locale string   Locale code to push, e.g., es, fr (omit to push all)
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

