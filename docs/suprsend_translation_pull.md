## suprsend translation pull

Download template translation files to a local directory

### Synopsis

Download template translation files from a workspace to local JSON files. Saves one JSON file per translation, named by its filename (e.g. `candidate.es.json`), to the output directory (default `./suprsend/translations`), overwriting existing files with the same name.

```
suprsend translation pull [flags]
```

### Examples

```
  # Pull all translations (always pass --dir in scripts and agent shells:
  # without it, and with no default directory yet, the command exits 64)
  suprsend translation pull --dir ./suprsend/translations

  # Pull to a custom directory
  suprsend translation pull --dir ./my-translations

  # Pull draft translations
  suprsend translation pull --dir ./suprsend/translations --mode draft
```

### Options

```
  -d, --dir string    Directory to save translation files to (default: ./suprsend/translations)
  -F, --force         Skip directory confirmation prompt, use default path
  -h, --help          help for pull
  -m, --mode string   Version mode: draft or live (default "live")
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

* [suprsend translation](suprsend_translation.md)	 - Manage template translation files

