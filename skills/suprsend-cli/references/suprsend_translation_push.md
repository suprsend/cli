# suprsend translation push

Upload template translation files to a workspace as drafts (--commit to go live)

Upload local template translation JSON files to a workspace. Reads all .json files from the input directory (default `./suprsend/translations`) and saves them as drafts; --json is used instead of the directory. --commit then publishes **every** draft translation change in the workspace, not only the files of this push; it is skipped when a file failed to push.

```
suprsend translation push [flags]
```

## Examples

```
  # Push translations from default directory
  suprsend translation push

  # Push and commit to live immediately
  suprsend translation push --commit

  # Dry run: check that the local files parse, without calling the API
  suprsend translation push --dry-run
```

### Tips

- Push first lists the workspace's draft translation files and sends only the files whose content differs. Each file is reported on stdout as `created`, `updated`, `unchanged` (not sent) or `failed`; with `--commit`, a final `translations` line says `committed` or `unchanged`. With `-o json` the result is one JSON object with `items` and `counts`.
- `--commit` publishes all pending draft translation files in the workspace, including ones someone else drafted. If any file of this push failed, nothing is committed and the command exits non-zero. The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`.
- `--dry-run` makes no API calls: every local file that parses is reported `would-push`, including ones a real push would report `unchanged`, and the workspace is not checked.

### Options

```
  -c, --commit                  Promote changes from draft to live after pushing
      --commit-message string   With --commit: message describing the changes being committed
  -d, --dir string              Directory containing translation JSON files (default: ./suprsend/translations)
  -n, --dry-run                 Parse the local files and list them as would-push, without calling the API (no comparison with the workspace)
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

