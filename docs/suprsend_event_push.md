## suprsend event push

Create or update events in a workspace from local files (takes effect at once)

### Synopsis

Push event definitions from local per-event directories to a workspace in a single bulk request. Reads `event.json` from every subdirectory of the input directory (default `./suprsend/events`); the event name comes from the `name` field inside each file, not from the directory name. Events have no draft: a push takes effect in the workspace at once, and there is no `event commit`.

```
suprsend event push [flags]
```

### Examples

```
  # Push all events from default directory
  suprsend event push

  # Push from a custom directory
  suprsend event push --dir ./my-events

  # Push an event inline via JSON, linked to the "user-signup" schema
  suprsend event push --json '{"events":[{"name":"user_signed_up","payload_schema":{"schema":"user-signup"}}]}'

  # Dry run: check that the local files parse, without calling the API
  suprsend event push --dry-run
```

### Options

```
  -d, --dir string    Directory containing per-event subdirectories (default: ./suprsend/events)
  -n, --dry-run       Parse the local files and list every event as would-push, without calling the API (no comparison with the workspace)
  -h, --help          help for push
  -j, --json string   Events payload as a JSON object with an "events" array, e.g. '{"events":[{"name":"user_signed_up","description":"Signup completed","payload_schema":{"schema":"user-signup","version_no":1}}]}'. payload_schema links the event to an existing schema by slug (version_no is optional); it is not an inline JSON Schema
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

* [suprsend event](suprsend_event.md)	 - Manage events

