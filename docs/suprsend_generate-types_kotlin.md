## suprsend generate-types kotlin

Generate Kotlin types from JSON Schema

### Synopsis

Generate Kotlin type definitions from trigger payload schemas. Produces data classes in a single output file with the specified package name.

```
suprsend generate-types kotlin [flags]
```

### Options

```
  -h, --help                 help for kotlin
      --mode string          Schema version to generate from: draft or live (default "live")
      --output-file string   Output file path for generated types (default "SuprsendTypes.kt")
      --package string       Kotlin package name for generated data classes (default "suprsend")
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

