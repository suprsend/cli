## suprsend generate-types

Generate type definitions from JSON Schema

### Synopsis

Generate typed code from trigger payload JSON schemas. Fetches schemas linked to workflows and events from a workspace and generates type definitions in the target language.

### Options

```
  -h, --help   help for generate-types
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

* [suprsend](suprsend.md)	 - CLI to interact with SuprSend, a Notification Infrastructure
* [suprsend generate-types dart](suprsend_generate-types_dart.md)	 - Generate Dart types from JSON Schema
* [suprsend generate-types go](suprsend_generate-types_go.md)	 - Generate Go types from JSON Schema
* [suprsend generate-types java](suprsend_generate-types_java.md)	 - Generate Java types from JSON Schema
* [suprsend generate-types kotlin](suprsend_generate-types_kotlin.md)	 - Generate Kotlin types from JSON Schema
* [suprsend generate-types python](suprsend_generate-types_python.md)	 - Generate Python types from JSON Schema
* [suprsend generate-types swift](suprsend_generate-types_swift.md)	 - Generate Swift types from JSON Schema
* [suprsend generate-types typescript](suprsend_generate-types_typescript.md)	 - Generate TypeScript types from JSON Schema

