# suprsend category push

Replace a workspace's draft preference categories with the local file (--commit to go live)

Upload local preference categories and translations to a workspace. Reads `categories.json` and `translations/<locale>.json` from the input directory (default `./suprsend/preference_categories`). Categories are staged as a draft unless --commit is passed. A push replaces the whole draft tree: a category that is in the workspace but not in `categories.json` is removed (from live too with --commit). Translation files (every locale except `en`) are pushed first and take effect immediately, with or without --commit.

```
suprsend category push [flags]
```

## Examples

```
  # Push from local files (default directory)
  suprsend category push

  # Push from a custom directory
  suprsend category push --dir ./my-categories

  # Push and commit to live immediately
  suprsend category push --commit

  # Push categories inline via JSON
  suprsend category push --json '{"categories": {...}}'
```

### Tips

- Categories are written to the **draft** state. Run `suprsend category commit` to promote draft → live, or pass `--commit` to push + commit in one step.
- A push **replaces the whole draft tree**, it does not merge: any category in the workspace that is missing from `categories.json` is removed from the draft, and with `--commit` from live. Start from a fresh `category pull` and edit that file. The result line names what was removed (`removed from the draft, not in the file: ...`), and `--dry-run` names what would be. `--json` is used instead of the files in `--dir`.
- Translations are not drafted: every non-English `translations/<locale>.json` (or `translations` entry in `--json`) is pushed **live immediately**, with or without `--commit`, before the categories are pushed.
- `--dry-run` compares with the workspace and sends nothing: `preference_categories` is reported `would-create`, `would-update` or `unchanged` (with `--commit`, `would-commit` when there is nothing to send and the draft differs from live; a file that matches live stays `unchanged`, and a draft with other pending changes is then left alone and not committed), and the detail names the categories a real push would **remove** (`would be removed from the draft, not in the file: ...`). Each translation locale is read, compared and reported `would-create`, `would-update` or `unchanged` too. Run it before every category push. The commit itself is not simulated: a commit the service would refuse (a removed category still used by an active workflow) is only caught by the real run. It needs a working token and an existing workspace, since it reads from the API; it writes nothing.
- The `--commit` confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) it proceeds without asking, even without `-F`.
- The result lists each translation locale and then `preference_categories` as `created` or `updated` (saved as draft), `unchanged`, `committed` or `failed`. `unchanged` means nothing was sent: the draft already matches `categories.json` (with `--commit`, the draft already matched live), or the file matches live while the draft has other pending changes, which are then left alone and **not committed** even with `--commit` (the line says so; exit code 0). With `--commit` the push and the commit are one step on the server: if the commit is refused (a removed category is still used by an active workflow), exit code 1 and the draft is left as it was. If the draft changes in the workspace while the push runs, it fails with `api-conflict` and nothing is saved; run it again. The error code is `api-conflict`, or `api-validation-failed` for a refused commit, unless a locale failed in the same run: then it is `api-internal` and the reasons are in `details.failures`. Locales are `created`, `updated` or `unchanged` the same way, followed by a summary; with `-o json` it is one JSON object with `items` and `counts`.

### Options

```
  -c, --commit                  Promote changes from draft to live after pushing
      --commit-message string   With --commit: message describing the changes being committed
  -d, --dir string              Directory containing category files (default: ./suprsend/preference_categories)
  -n, --dry-run                 Compare with the workspace and report what a real push would do, including the categories it would remove, without changing anything (reads only)
  -F, --force                   Skip confirmation prompt when --commit is set
  -h, --help                    help for push
  -j, --json string             Categories (and optional translations) as a JSON object. Required "categories" key holds the preference category structure. Optional "translations" key maps locale codes to objects with "sections" and "categories" keys, e.g. '{"categories":{"root_categories":[...]},"translations":{"es":{"sections":{"key":{"name":"...","description":"..."}},"categories":{"key":{"name":"...","description":"..."}}}}}'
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

