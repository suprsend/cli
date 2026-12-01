# suprsend sync

Copy assets from one workspace to another and make them live there

Sync notification assets from one workspace to another. For each asset type, sync pulls the source workspace (`--from`, default `staging`, in `--mode`, default `live`) into a local directory (`./suprsend/<type-dir>/`, or `<dir>/<type-dir>/` with `--dir`, where `<type-dir>` is `workflows`, `schemas`, `events`, `templates`, `translations` or `preference_categories`), then pushes every asset found in that directory to the destination workspace (`--to`, default `production`) and commits it, so synced assets go live in the destination immediately. `--mode` applies to workflows, schemas, categories, templates and translations; events and category translations have a single version. With categories, sync also copies the category translations (every locale except `en`) through `<dir>/preference_categories/translations/` and pushes them live. Supports syncing all asset types or a specific type (workflow, schema, event, category, translation, template). Source and destination workspaces must be different.

```
suprsend sync [flags]
```

## Examples

```
  # Sync all assets from staging to production (pushes and commits to live)
  suprsend sync --from staging --to production

  # Sync only workflows
  suprsend sync --from staging --to production --assets workflow

  # Dry run: see what a sync would create, update or remove in production, without changing anything
  suprsend sync --from staging --to production --dry-run

  # Sync through a fresh directory so only assets that exist in staging are pushed
  suprsend sync --from staging --to production --dir ./sync-tmp
```

### Tips

- `--from` is the source (default `staging`), `--to` is the destination (default `production`); they must be different workspaces. Sync pushes **and commits** every asset type, so changes go **live** in the destination immediately. There is no draft-only sync.
- Categories are replaced as a whole tree: a category that exists only in `--to` is **deleted** there, and that goes live. The `preference_categories` result line names them (`removes categories that are only in <to>: ...`), in a dry run too, so run `--dry-run` first. No other asset type is ever deleted in the destination.
- Result statuses: `committed` (live), `unchanged` (the destination already matched), `pushed` for events, translation files and category translations (events and category translations have no draft, so they are live at once; translation files go live with the `translations` line that follows), `failed`; in a dry run `would-create` / `would-update` / `would-commit` / `unchanged`.
- Committing is per asset: a workflow or schema that is saved as a draft but not committed (for example a workflow that fails validation) counts as a failure, and sync exits non-zero after trying the rest. Template variants that fail pre-commit validation are skipped while the valid ones are committed; the skipped variants are named in that template's result line, and a template with no valid changed variant counts as a failure. Events the destination rejects (typically a `payload_schema` pinned to a schema `version_no` that does not exist there, since each workspace numbers schema versions separately) are listed and count as a failure; the other events are still saved. Assets with nothing to commit (the destination already matches) count as success, so re-running sync is safe.
- Sync pushes **every** asset in the local sync directory, not just what it pulled: local-only workflows, schemas, events, templates or translation files under `./suprsend/{workflows,schemas,events,templates,translations}/` are pushed and committed too. Categories are the exception: `categories.json` is overwritten from the source. Pulled assets overwrite local files with the same slug. Use a fresh `--dir` to sync exactly what exists in the source.
- `--dry-run` is a preview: it changes nothing in the destination and **nothing in your local files**. It pulls the source into a temporary copy of the sync directory, compares every asset in it with the destination, and reports `would-create`, `would-update` (templates name the parts that differ), `would-commit` (nothing to send, but the destination's draft differs from live, so the commit publishes it) or `unchanged` (the destination already has it and nothing would go live; for a category tree that matches what is live there, a pending draft is left as it is). A `would-update` that says `nothing new goes live` replaces a pending draft with what is already live. For categories it names the ones a real run would remove, and for a template it names draft variants in the destination that a commit would publish along with yours. It needs both workspaces to exist. Nothing is validated server-side: a workflow or variant the destination would reject is only caught by the real run. Add `--assets <type>` to scope to one resource type (workflow / schema / event / category / translation / template).
- The confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) sync starts immediately, even without `--force`.

### Options

```
  -a, --assets string           Asset types to sync: all, workflow, schema, event, category, translation, or template (default "all")
      --commit-message string   Commit message applied to every committed resource in this sync run
  -d, --dir string              Local directory for intermediate file storage; each asset type uses a subdirectory (default: ./suprsend)
  -n, --dry-run                 Compare the source with the destination and report what a real sync would do, without changing the destination or the local files (reads only)
  -F, --force                   Skip confirmation prompt
  -S, --from string             Source workspace to pull assets from (default "staging")
  -h, --help                    help for sync
  -m, --mode string             Version of the source assets to pull: draft or live (default "live")
  -t, --to string               Destination workspace to push assets to (default "production")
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

