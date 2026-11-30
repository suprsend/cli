## suprsend schema

Manage trigger payload schemas

### Synopsis

Manage trigger payload schemas. Schemas define the JSON structure for workflow and event trigger payloads. Subcommands let you list, print one, pull to local files, push from local files (as drafts), and commit a draft to live.

```
suprsend schema [flags]
```

### Examples

```
  suprsend schema list
  suprsend schema get order-placed
  suprsend schema pull --dir ./suprsend/schemas
  suprsend schema push order-placed --commit
```

### Options

```
  -h, --help               help for schema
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

* [suprsend](suprsend.md)	 - CLI to interact with SuprSend, a Notification Infrastructure
* [suprsend schema commit](suprsend_schema_commit.md)	 - Publish a schema's draft to live
* [suprsend schema get](suprsend_schema_get.md)	 - Print a schema record (its JSON Schema is under json_schema)
* [suprsend schema list](suprsend_schema_list.md)	 - List the trigger payload schemas in a workspace
* [suprsend schema pull](suprsend_schema_pull.md)	 - Download schemas from a workspace to local files
* [suprsend schema push](suprsend_schema_push.md)	 - Upload local schemas to a workspace as drafts (--commit to go live)

