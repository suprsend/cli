## suprsend translation push

Upload template translation files to a workspace as drafts (--commit to go live)

### Synopsis

Upload local template translation JSON files to a workspace. Reads all .json files from the input directory (default `./suprsend/translations`) and saves them as drafts; --json is used instead of the directory. --commit then publishes **every** draft translation change in the workspace, not only the files of this push; it is skipped when a file failed to push.

```
suprsend translation push [flags]
```

### Examples

```
  # Push translations from default directory
  suprsend translation push

  # Push and commit to live immediately
  suprsend translation push --commit

  # Dry run: see which files differ from the workspace's drafts, without changing anything
  suprsend translation push --dry-run
```

### Options

```
  -c, --commit                  Promote changes from draft to live after pushing
      --commit-message string   With --commit: message describing the changes being committed
  -d, --dir string              Directory containing translation JSON files (default: ./suprsend/translations)
  -n, --dry-run                 Compare with the workspace and report what a real push would do, without changing anything (reads only)
  -F, --force                   Skip confirmation prompt when --commit is set
  -h, --help                    help for push
  -j, --json string             Translations as a JSON object mapping translation file names without the .json extension to their content objects, e.g. '{"candidate.es":{"key":"valor"},"fr":{"key":"valeur"}}' pushes candidate.es.json and fr.json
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

