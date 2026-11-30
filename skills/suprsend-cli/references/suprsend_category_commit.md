# suprsend category commit

Publish the workspace's draft preference categories to live

Publish the workspace's draft preference categories to live. It does not read `categories.json`: it commits whatever draft is in the workspace, so run `category push` first (or use `category push --commit`). Before committing, it also pushes every non-English translation file from the `translations/` subdirectory of --dir (default `./suprsend/preference_categories/translations`); a translation push error does not stop the commit, but the command then exits non-zero.

```
suprsend category commit [flags]
```

## Examples

```
  # Commit categories to live
  suprsend category commit

  # Commit in the production workspace
  suprsend category commit --workspace production

  # Commit with a message
  suprsend category commit --commit-message "Update notification preferences"
```

### Tips

- Commit is irreversible: it promotes the draft to **live**. End-users immediately see the new preference categories on their notification settings page.
- Local translation files in the `translations/` subdirectory are pushed (live) before the commit. If a locale fails to push, the categories are still committed, but the command exits non-zero and names the failure. Run `suprsend category translation push` first to fix translations separately.
- The confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. `--dry-run` makes no API calls: it reports only `preference_categories` as `would-commit` and does not list the translation files a real run pushes live first.

### Options

```
      --commit-message string   Message describing the changes being committed
  -d, --dir string              Directory whose translations/ subdirectory is pushed before the commit; categories.json in it is not read (default: ./suprsend/preference_categories)
  -n, --dry-run                 Report would-commit without calling the API (translation files are not listed)
  -F, --force                   Skip confirmation prompt
  -h, --help                    help for commit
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

