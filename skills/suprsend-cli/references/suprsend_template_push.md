# suprsend template push

Upload local template files to a workspace as drafts (--commit to go live)

Upload local templates (fields, variants, mock data and variant order) to a workspace's draft. Pass a slug as a positional argument or via --slug to push a single template, or omit to push all. Push only creates and updates: deleting a variant directory, `mock_data.json` or a template directory locally does not remove it from the workspace.

Local layout: each template lives in `<dir>/<slug>/` (default dir `./suprsend/templates`):

- `template.json`: `$schema`, `slug`, `name`, `description`, `tags`, `enabled_channels`, and `variant_order` (variant ids in order, keyed by `<channel>` or `<channel>/<tenant_id>` for tenant-specific ordering). Push sends `name`, `description`, `tags`, `enabled_channels` and `variant_order`; a field that is missing or `null` in the file keeps its current value (an explicit `[]` clears `enabled_channels`), and `"description": ""` clears the description. `slug` is informational: the directory name is the slug.
- `mock_data.json`: mock data used for previews (optional).
- `<channel>/<variant_id>/variant.json`: one directory per variant.
- `<channel>/_tenants/<tenant_id>/<variant_id>/variant.json`: tenant-specific variants.
- Body files next to `variant.json`, referenced from it as `"@<file>"`: `body.raw.html`, `body.raw.txt`, `body.designer.json`, `body.designer.html`, `body.designer.txt`, `body.plain_text.txt` (email), `body.block.jsonnet` (Slack / MS Teams block kit), `body.card.jsonnet` (MS Teams jsonnet card), `body.md` (inbox). Push inlines them back into the variant. A reference must be `@` plus exactly the file name listed here for that field: any other string (say `"@welcome.html"`) is not a reference and is pushed as the literal body text. A referenced file that is missing fails that template.

The variant's channel, id, and tenant are read from the fields inside `variant.json`; the directory names only have to follow the shape above.

```
suprsend template push [<slug>] [flags]
```

## Examples

```
  # Push all templates from default directory
  suprsend template push

  # Push a single template and commit to live immediately
  suprsend template push welcome-email --commit

  # Commit only the variants that pass validation
  suprsend template push welcome-email --commit --skip-invalid

  # Dry run: see which templates and parts differ from the workspace, without changing anything
  suprsend template push --dry-run
```

### Tips

- Push writes to the **draft** state. Run `suprsend template commit` to promote draft → live, or pass `--commit` to push + commit in one step.
- `--dry-run` makes the same reads and the same decision as a real push, and sends nothing: each template is reported `would-create`, `would-update` (the detail names the parts that differ, such as `email/default` or `mock data`), `unchanged`, `skipped`, or `failed` for a conflict or a refused `--commit` (exit code 1, as in a real run). With `--commit`, a template that would be sent says `then committed to live`, and one with nothing to send is `would-commit` when its draft differs from live, and `unchanged` (`no changes to commit`) when the draft is already live, as in a real run. Use it as a review gate before a push. Variants are not validated server-side, so an invalid one is only caught by the real commit. It needs a working token and an existing workspace, since it reads from the API; it writes nothing, there or in `.suprsend-state.json`.
- With `--commit`, all changed variants are committed together, and one invalid variant fails the commit. `--skip-invalid` runs a pre-commit validation and commits only the variants that pass; the skipped ones are listed in the result. If every changed variant fails, nothing is committed and push exits non-zero; if nothing changed, the template is reported as `unchanged`.
- The `--commit` confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) it proceeds without asking; `-F/--force` skips it on a TTY too.
- Each template is reported on stdout as `created`, `updated` (the detail names the parts sent, such as `email/default` or `mock data`), `unchanged` (nothing differed from the workspace's draft, so nothing was sent; with `--commit`, either the draft already matched live, or the detail starts `not committed:` and nothing went live, see the state tip), `skipped` (see the state tip), `committed` or `failed`, followed by a summary; with `-o json` the result is one JSON object with `items` and `counts`.
- A template is pushed in parts: its fields (name, description, tags, enabled_channels), each variant, mock data and variant order, and only the parts that differ from the workspace's draft are sent. Pull and push keep `.suprsend-state.json` in the templates directory (commit it with the files): what each part looked like, per API host and workspace, at the last pull or push. A part changed only in the workspace since then (say, a variant edited in the dashboard) is skipped rather than overwritten, and named in the detail; with `--commit` that is an error, so nobody else's draft goes live unseen. For the same reason `--commit` fails when the workspace's draft has a variant that isn't in your files and is new or differs from live (a commit publishes the whole draft): pull with `--mode draft` to review it, or pass `--overwrite` to commit it as it is (the result names it). A part changed on both sides fails the template as a conflict (code `api-conflict`) before anything is sent. Pull again to get the workspace's version, or pass `--overwrite` to push your copy anyway. Without a record for that workspace, every part that differs is sent. A pull takes the live version by default, while push compares with the draft. Parts whose draft differed from live at the pull are someone's pending work: push leaves them alone and names them in the detail, a local edit to one fails as a conflict, and `--commit` does not publish them (with nothing else to send the template is `unchanged, not committed`; with other parts to send it fails). Pull with `--mode draft` to work on the draft, or pass `--overwrite` to replace it.

### Options

```
  -c, --commit                  Commit the pushed templates to live
      --commit-message string   With --commit: commit message describing the changes
  -d, --dir string              Input directory for templates (default: ./suprsend/templates)
  -n, --dry-run                 Compare with the workspace and report what a real push would do, without changing anything (reads only)
  -F, --force                   Skip the confirmation prompt for --commit
  -h, --help                    help for push
      --overwrite               Push your copy of each part even when the workspace's version changed since the last pull or push, replacing that change
      --skip-invalid            With --commit: commit only the variants that pass pre-commit validation and list the ones skipped
  -g, --slug string             Slug of a specific template to push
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

