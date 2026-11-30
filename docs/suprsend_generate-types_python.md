## suprsend generate-types python

Generate Python types from JSON Schema

### Synopsis

Generate Python type definitions from trigger payload schemas. Fetches linked schemas from the workspace and generates a single Python file with type classes. By default the classes are Pydantic `BaseModel`s, so the generated file imports `pydantic` and the project must have it installed; pass `--pydantic=false` for plain dataclasses with no dependency.

```
suprsend generate-types python [flags]
```

### Options

```
  -h, --help                 help for python
      --mode string          Schema version to generate from: draft or live (default "live")
      --output-file string   Output file path for generated types (default "suprsend_types.py")
      --pydantic             Generate Pydantic BaseModel classes (needs the pydantic package) instead of plain dataclasses (default true)
  -w, --workspace string     Workspace slug, e.g. staging or production (default: $SUPRSEND_WORKSPACE, else the profile's workspace, else staging)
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

### SEE ALSO

* [suprsend generate-types](suprsend_generate-types.md)	 - Generate type definitions from JSON Schema

