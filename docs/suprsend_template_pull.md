## suprsend template pull

Download templates and their variants from a workspace to local files

### Synopsis

Download templates, with their variants, mock data and variant order, from a workspace to local files. Pass a slug as a positional argument or via --slug to pull a single template, or omit to pull all. Each pulled template's `<dir>/<slug>/` directory is deleted and rewritten.

Local layout: each template lives in `<dir>/<slug>/` (default dir `./suprsend/templates`):

- `template.json`: `$schema`, `slug`, `name`, `description`, `tags`, `enabled_channels`, and `variant_order` (variant ids in order, keyed by `<channel>` or `<channel>/<tenant_id>` for tenant-specific ordering). Push sends `name`, `description`, `tags`, `enabled_channels` and `variant_order`; a field that is missing or `null` in the file keeps its current value (an explicit `[]` clears `enabled_channels`), and `"description": ""` clears the description. `slug` is informational: the directory name is the slug.
- `mock_data.json`: mock data used for previews (optional).
- `<channel>/<variant_id>/variant.json`: one directory per variant.
- `<channel>/_tenants/<tenant_id>/<variant_id>/variant.json`: tenant-specific variants.
- Body files next to `variant.json`, referenced from it as `"@<file>"`: `body.raw.html`, `body.raw.txt`, `body.designer.json`, `body.designer.html`, `body.designer.txt`, `body.plain_text.txt` (email), `body.block.jsonnet` (Slack / MS Teams block kit), `body.card.jsonnet` (MS Teams jsonnet card), `body.md` (inbox). Push inlines them back into the variant. A reference must be `@` plus exactly the file name listed here for that field: any other string (say `"@welcome.html"`) is not a reference and is pushed as the literal body text. A referenced file that is missing fails that template.

The variant's channel, id, and tenant are read from the fields inside `variant.json`; the directory names only have to follow the shape above.

```
suprsend template pull [<slug>] [flags]
```

### Examples

```
  # Pull all templates (always pass --dir in scripts and agent shells)
  suprsend template pull --dir ./suprsend/templates

  # Pull a single template by slug
  suprsend template pull welcome-email --dir ./suprsend/templates

  # Pull the draft version, using the flag form for the slug
  suprsend template pull --slug welcome-email --dir ./my-templates --mode draft
```

### Options

```
  -d, --dir string    Output directory for templates (default: ./suprsend/templates)
  -F, --force         Force using default directory without prompting
  -h, --help          help for pull
  -m, --mode string   Version mode: draft or live (default "live")
  -g, --slug string   Slug of a specific template to pull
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

