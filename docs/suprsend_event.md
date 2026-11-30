## suprsend event

Manage events

### Synopsis

Manage events. Subcommands let you list events, get a single event, pull event definitions to local files, and push event definitions (name, description, schema link) to a workspace. Events have no draft and live versions and there is no `event commit`: a push takes effect at once.

```
suprsend event [flags]
```

### Examples

```
  suprsend event list --output json
  suprsend event get ORDER_RECEIVED
  suprsend event pull --dir ./suprsend/events
  suprsend event push --dir ./suprsend/events
```

### Options

```
  -h, --help               help for event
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
* [suprsend event get](suprsend_event_get.md)	 - Print an event by its name
* [suprsend event list](suprsend_event_list.md)	 - List the events in a workspace
* [suprsend event pull](suprsend_event_pull.md)	 - Download events from a workspace to local files
* [suprsend event push](suprsend_event_push.md)	 - Create or update events in a workspace from local files (takes effect at once)

