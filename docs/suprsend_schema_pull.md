## suprsend schema pull

Download schemas from a workspace to local files

### Synopsis

Download schema definitions from a workspace to local JSON files. Each schema is saved as `<dir>/<slug>/schema.json` (slug, name, description, and `is_enabled`) plus `<dir>/<slug>/payload_schema.json` (the JSON Schema), default dir `./suprsend/schemas`. Pass a slug as a positional argument or via --slug to pull a single schema, or omit to pull all.

```
suprsend schema pull [<slug>] [flags]
```

### Examples

```
  # Pull all schemas (always pass --dir in scripts and agent shells)
  suprsend schema pull --dir ./suprsend/schemas

  # Pull a single schema by slug
  suprsend schema pull order-placed --dir ./suprsend/schemas

  # Pull the draft version, using the flag form for the slug
  suprsend schema pull --slug order-placed --dir ./my-schemas --mode draft
```

### Options

```
  -d, --dir string    Directory to save schema files to (default: ./suprsend/schemas)
  -F, --force         Skip directory confirmation prompt, use default path
  -h, --help          help for pull
  -m, --mode string   Version mode: draft or live (default "live")
  -g, --slug string   Schema slug to pull (omit to pull all)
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

