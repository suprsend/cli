## suprsend generate-types java

Generate Java types from JSON Schema

### Synopsis

Generate Java type definitions from trigger payload schemas. Writes one file per workflow or event linked to a schema, named `<Name>Workflow.java` or `<Name>Event.java`, into the package's directory under the current directory (the default package `suprsend.types` gives `suprsend/types/`). There is no --output-file. Supports Lombok annotations with --lombok.

```
suprsend generate-types java [flags]
```

### Options

```
  -h, --help               help for java
      --lombok             Add Lombok annotations to generated classes
      --mode string        Schema version to generate from: draft or live (default "live")
      --package string     Java package name for generated classes (default "suprsend.types")
  -w, --workspace string   Workspace slug, e.g. staging or production (default: $SUPRSEND_WORKSPACE, else the profile's workspace, else staging)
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

