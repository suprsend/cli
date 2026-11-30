# suprsend template commit

Publish a template's draft to live

Commit a template from draft to live in a workspace. Pass the template slug as a positional argument or via --slug. Once committed, the draft is the live version that workflows send.

```
suprsend template commit [<slug>] [flags]
```

## Examples

```
  # Commit a template to live (positional slug)
  suprsend template commit welcome-email

  # Commit using the flag form
  suprsend template commit --slug welcome-email

  # Commit only the variants that pass validation
  suprsend template commit welcome-email --skip-invalid

  # Dry run: echo what the command would do, without calling the API
  suprsend template commit welcome-email --dry-run
```

### Tips

- Commit is irreversible: it promotes the draft to **live**, overwriting the previous live version. Affected workflows immediately render the new content.
- If you didn't author the draft locally, run `suprsend template get --slug <slug> --mode draft` first to inspect what will become live.
- Unlike `template push --commit`, `commit` does not look at your local files or `.suprsend-state.json`: it publishes whatever is in the workspace's draft, including edits someone else made in the dashboard.
- All changed variants are committed together, and one invalid variant fails the commit. `--skip-invalid` runs a pre-commit validation and commits only the variants that pass; the skipped ones are listed in the result (the command fails if every changed variant fails).
- The confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) the commit proceeds without asking; `-F/--force` skips it on a TTY too. `--dry-run` makes no API calls: it reports the slug as `would-commit` without checking that the template or the workspace exists, that the draft has changes, or that it is valid.
- The result says `committed`, or `unchanged` when the draft already matched live. With `-o json` it is one JSON object with `items` and `counts`.

### Options

```
      --commit-message string   Commit message describing the changes
  -n, --dry-run                 Report would-commit without calling the API (the slug and the draft are not checked)
  -F, --force                   Skip the confirmation prompt
  -h, --help                    help for commit
      --skip-invalid            Commit only the variants that pass pre-commit validation and list the ones skipped
  -g, --slug string             Template slug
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

