## suprsend schema push

Upload local schemas to a workspace as drafts (--commit to go live)

### Synopsis

Upload local schemas to a workspace. For every subdirectory `<dir>/<slug>/` of the input directory (default `./suprsend/schemas`), reads `schema.json` (name, description, and `is_enabled` if present) and `payload_schema.json` (the JSON Schema), validates the payload schema locally, and pushes both; the directory name is used as the slug. By default, changes are staged as drafts. Use --commit to also promote to live. Pass a slug as a positional argument or via --slug to push a single schema, or omit to push all. With a slug, --json takes the JSON Schema inline instead of reading the slug's files.

```
suprsend schema push [<slug>] [flags]
```

### Examples

```
  # Push all schemas from default directory
  suprsend schema push

  # Push a single schema and commit to live immediately
  suprsend schema push order-placed --commit

  # Push an inline JSON Schema instead of reading payload_schema.json
  suprsend schema push order-placed --json '{"type":"object","properties":{"order_id":{"type":"string"}},"required":["order_id"]}'

  # Dry run: check the local files and compile each JSON Schema, without calling the API
  suprsend schema push --dry-run
```

### Options

```
  -c, --commit                  Promote changes from draft to live after pushing
      --commit-message string   With --commit: message describing the changes being committed
  -d, --dir string              Directory containing schema files (default: ./suprsend/schemas)
  -n, --dry-run                 Check the local files and list them as would-push, without calling the API (no comparison with the workspace)
  -F, --force                   Skip confirmation prompt when --commit is set
  -h, --help                    help for push
  -j, --json string             Payload JSON Schema as a JSON object, used instead of payload_schema.json (requires a slug, positional or --slug). Must be a valid JSON Schema with root type "object", e.g. '{"type":"object","properties":{"key":{"type":"string"}}}'
  -g, --slug string             Schema slug to push (omit to push all)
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

* [suprsend schema](suprsend_schema.md)	 - Manage trigger payload schemas

