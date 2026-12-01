## suprsend template push

Upload local template files to a workspace as drafts (--commit to go live)

### Synopsis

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

### Examples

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

### SEE ALSO

* [suprsend template](suprsend_template.md)	 - Manage templates

