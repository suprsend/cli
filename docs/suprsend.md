## suprsend

CLI to interact with SuprSend, a Notification Infrastructure

### Synopsis

SuprSend is a robust notification infrastructure that helps you deploy multi-channel product notifications effortlessly and take care of user experience.

This CLI lets you interact with your SuprSend workspace and do actions like fetching/modifying template, workflows etc.

### Options

```
      --config string          config file (default: $HOME/.suprsend.yaml)
  -h, --help                   help for suprsend
      --no-color               Disable color output (default: $NO_COLOR)
  -o, --output string          Output format: pretty, json, or yaml (default "pretty")
      --profile name           Profile to use, by name (default: $SUPRSEND_PROFILE, else the config file's active profile). $SUPRSEND_SERVICE_TOKEN, $SUPRSEND_MGMNT_URL and $SUPRSEND_BASE_URL, when set, still override the profile's values
  -q, --quiet                  Suppress info and warning output (results and errors are still shown)
  -s, --service-token string   Service token (default: $SUPRSEND_SERVICE_TOKEN, else the profile's)
  -v, --verbosity string       Log level (debug, info, warn, error, fatal, panic). When stderr is not a terminal or with -o json, log lines are dropped unless this flag is passed (default "info")
```

### SEE ALSO

* [suprsend category](suprsend_category.md)	 - Manage preference categories
* [suprsend completion](suprsend_completion.md)	 - Generate the autocompletion script for the specified shell
* [suprsend env](suprsend_env.md)	 - Show the environment variables the CLI reads and the settings in use
* [suprsend event](suprsend_event.md)	 - Manage events
* [suprsend generate-types](suprsend_generate-types.md)	 - Generate type definitions from JSON Schema
* [suprsend profile](suprsend_profile.md)	 - Manage saved profiles (service token, API URLs, default workspace)
* [suprsend schema](suprsend_schema.md)	 - Manage trigger payload schemas
* [suprsend sync](suprsend_sync.md)	 - Copy assets from one workspace to another and make them live there
* [suprsend template](suprsend_template.md)	 - Manage templates
* [suprsend translation](suprsend_translation.md)	 - Manage template translation files
* [suprsend version](suprsend_version.md)	 - Print the CLI version
* [suprsend whoami](suprsend_whoami.md)	 - Show which profile, host and workspace commands will use
* [suprsend workflow](suprsend_workflow.md)	 - Manage workflows
* [suprsend workspace](suprsend_workspace.md)	 - List the workspaces a service token can reach

