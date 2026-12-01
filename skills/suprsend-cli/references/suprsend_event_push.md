# suprsend event push

Create or update events in a workspace from local files (takes effect at once)

Push event definitions from local per-event directories to a workspace in a single bulk request. Reads `event.json` from every subdirectory of the input directory (default `./suprsend/events`); the event name comes from the `name` field inside each file, not from the directory name. Events have no draft: a push takes effect in the workspace at once, and there is no `event commit`.

```
suprsend event push [flags]
```

## Examples

```
  # Push all events from default directory
  suprsend event push

  # Push from a custom directory
  suprsend event push --dir ./my-events

  # Push an event inline via JSON, linked to the "user-signup" schema
  suprsend event push --json '{"events":[{"name":"user_signed_up","payload_schema":{"schema":"user-signup"}}]}'

  # Dry run: see which events differ from the workspace, without changing anything
  suprsend event push --dry-run
```

### Tips

- Push first lists the workspace's events and sends only the ones that are new or differ (by name, description and payload_schema). The API saves the valid events and reports each event separately. Each event is reported on stdout as `created`, `updated`, `unchanged` (not sent) or `failed`; rejected events (for example a `payload_schema` that names a schema or `version_no` that does not exist or is not live in the workspace) are listed by name and the command exits 1; the other events are still saved. With `-o json` the result is one JSON object with `items` and `counts`.
- An event is sent as given, not merged with what the workspace has: an event whose `payload_schema` is left out (in `event.json` or `--json`) has its existing schema link **removed**. Include every field you want to keep; `event pull` or `event get` shows the current ones. This differs from `schema push`, where a key left out keeps its value.
- `--dry-run` lists the workspace's events, compares, and sends nothing: each event is reported `would-create`, `would-update` or `unchanged`, and the detail says when a real push would remove the event's schema link. It needs a working token and an existing workspace, since it reads from the API; it writes nothing.
- The API stores event names in upper case: `Order_Placed` is saved, triggered and pulled as `ORDER_PLACED`.
- There is no rename: changing `name` in a pulled `event.json` and pushing creates a **new** event next to the old one, and workflows triggered by the old name keep using it. Push warns when a file's `name` no longer matches its directory.

### Options

```
  -d, --dir string    Directory containing per-event subdirectories (default: ./suprsend/events)
  -n, --dry-run       Compare with the workspace and report what a real push would do, without changing anything (reads only)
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

