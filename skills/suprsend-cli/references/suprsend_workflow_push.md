# suprsend workflow push

Upload local workflow files to a workspace as drafts (--commit to go live)

Upload local workflow definitions to a workspace. Reads `<dir>/<slug>/workflow.json` for every subdirectory of the input directory (default `./suprsend/workflows`); the directory name is used as the slug. By default, changes are staged as drafts. Use --commit to also promote to live. Pass a slug as a positional argument or via --slug to push a single workflow, or omit to push all. With a slug, --json pushes an inline workflow definition instead of reading a file. A subdirectory without a `workflow.json` (names starting with a dot are ignored) is reported `failed`, and the other workflows are still pushed.

```
suprsend workflow push [<slug>] [flags]
```

## Examples

```
  # Push all workflows from default directory
  suprsend workflow push

  # Push a single workflow and commit to live immediately
  suprsend workflow push welcome --commit

  # Dry run: see which workflows differ from the workspace, without changing anything
  suprsend workflow push --dry-run
```

### Tips

- Push writes to the **draft** state. Run `suprsend workflow commit` to promote draft → live, or pass `--commit` to push + commit in one step.
- `--dry-run` makes the same reads and the same decision as a real push, and sends nothing: each workflow is reported `would-create`, `would-update`, `unchanged`, `skipped`, or `failed` for a conflict (exit code 1, as in a real run). With `--commit`, a workflow that would be sent says `then committed to live`, and one with nothing to send is `would-commit` when its draft differs from live, and `unchanged` (`no changes to commit`) when the draft is already live, as in a real run. An item whose draft has pending changes that a live pull didn't bring is the exception: it stays `unchanged`, with a note about the pending draft (with `--commit`, the note says it is not committed). Use it as a review gate before a push. Nothing is validated server-side, so an invalid workflow is only caught by the real push. It needs a working token and an existing workspace, since it reads from the API; it writes nothing, there or in `.suprsend-state.json`.
- With `--commit`, a workflow that is saved as a draft but not committed is an error. Pushing one workflow (`workflow push <slug> --commit`) exits 1 for an invalid workflow (code `api-validation-failed`, with the validation errors in the message) and for any other commit failure. Pushing all workflows exits 1 if any of them fails (2 if every failure was a missing or unparseable local file): the error's code is then `api-internal` (or `file-parse-failed`) whatever the reasons, and each failed workflow's own reason is in the message and in `details.failures`. The other workflows are still pushed. A workflow whose draft already matches live counts as success (nothing to commit).
- `-F/--force` only skips the confirmation prompt for `--commit`; it does not change what is committed. The prompt only appears when stdin is a TTY, so in non-interactive shells (CI, agents) `--commit` proceeds without asking even without `-F`.
- Each workflow is reported on stdout as `created` or `updated` (saved as draft), `unchanged` (the workspace's draft already matches the file, so nothing was sent; with `--commit`, the draft already matched live), `skipped` (see the state tip), `committed` or `failed`, followed by a summary; with `-o json` the result is one JSON object with `items` and `counts`.
- Pull and push keep `.suprsend-state.json` in the workflows directory (commit it with the files): what each workflow looked like, per API host and workspace, at the last pull or push. Push compares the file and the workspace's draft with it: a workflow changed only in the workspace since then is `skipped` rather than overwritten with the stale file (with `--commit` that is an error, so nobody else's draft goes live unseen), and one changed on both sides fails as a conflict (code `api-conflict` when pushing one slug). Pull again to get the workspace's version, or pass `--overwrite` to push the file anyway. Without a record for that workspace (a first push, or files pulled from another workspace), push sends every workflow that differs from the draft. A pull takes the live version by default, while push compares with the draft. If the draft differed from live at the pull, it is someone's pending work: push reports the workflow `unchanged` with a note and leaves the draft alone (with `--commit` it is not committed), and a local edit to it fails as a conflict. Pull with `--mode draft` to work on the draft, or pass `--overwrite` to replace it. The order of a node's `channels`, `mandatory_channels` and `user_selection`, and of `trigger_events`, is ignored when comparing; the order of `routing_channels_sequence` is not, since it is the order channels are tried in (a SuprSend API older than December 2026, as a self-hosted one can be, returns that list in varying order, so such a workflow can read as changed when it isn't). Known API problem: a push does not save a smart routing node's `routing_basis` and `routing_channels_sequence`. The node is stored with `routing_basis: cost_low_to_high` and no error is reported, so pushing a workflow whose routing sequence was set in the dashboard resets it; read the workflow back with `workflow get --mode draft` after pushing one. `--json` keeps no record: it replaces the workspace's draft whenever it differs, with none of these checks, and with `--commit` publishes it.
- Enabled/disabled is a property of the workflow, not a version: an `is_enabled` in the file applies on push, without `--commit`. `workflow pull` writes the key. If a file has no `is_enabled`, a push leaves the workflow's enabled state as it is; a new workflow starts enabled. Use `workflow enable` / `workflow disable` to change only that.

### Options

```
  -c, --commit                  Promote changes from draft to live after pushing
      --commit-message string   With --commit: message describing the changes being committed
  -d, --dir string              Directory containing workflow subdirectories (default: ./suprsend/workflows)
  -n, --dry-run                 Compare with the workspace and report what a real push would do, without changing anything (reads only)
  -F, --force                   Skip confirmation prompt when --commit is set
  -h, --help                    help for push
  -j, --json string             Workflow definition as a JSON object, in the shape of a pulled workflow.json, e.g. '{"name":"My Workflow","tree":{"nodes":[...]}}' (requires a slug, positional or --slug). No state-file check is made: it replaces the draft
      --overwrite               Push your copy even when the workspace's version changed since the last pull or push, replacing that change
  -g, --slug string             Workflow slug to push (omit to push all)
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

