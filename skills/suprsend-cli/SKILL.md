---
name: suprsend-cli
description: "SuprSend CLI tool for managing SuprSend account and resources from the command line — workspaces, workflows, templates, categories, events, schemas, and translations. Use ONLY when the user wants the agent to RUN a `suprsend ...` command (e.g. \"push my template\", \"pull all workflows\", \"sync staging to prod\", \"generate Python types\") or asks about a specific CLI command's flags/behavior (\"what does `suprsend template commit --dry-run` do?\"). Do NOT load for documentation, lookup, or conceptual SuprSend questions (\"how does batching work\", \"what is a variant\", \"explain delivery nodes\") — load `suprsend-docs-support` for those. Do NOT load when the user is authoring workflow or template JSON without invoking the CLI — load `suprsend-workflow-schema` or `suprsend-template-schema` for those."
metadata:
  author: suprsend
  category: cli
---

# suprsend

SuprSend is a robust notification infrastructure that helps you deploy multi-channel product notifications effortlessly and take care of user experience.

This CLI lets you interact with your SuprSend workspace and do actions like fetching/modifying template, workflows etc.

## Notes

- Install: `npm install -g suprsend` (the package is `suprsend`; there is no `@suprsend/cli` package to install, and the `@suprsend/cli-<os>-<arch>` packages are pulled in by `suprsend` itself), or run it without installing as `npx suprsend`. Needs Node.js 18 or later; works on macOS, Linux and Windows. In CI pin the major version: `npm install -g suprsend@1`. Homebrew is macOS only, because the tap ships a cask: `brew tap suprsend/tap && brew install --cask suprsend`. In GitHub Actions: a step `run: npm install -g suprsend@1`, then steps that run `suprsend ... -w <workspace>` with `env: SUPRSEND_SERVICE_TOKEN: ${{ secrets.SUPRSEND_SERVICE_TOKEN }}`. Check the install with `suprsend --version`.
- `list` commands default to `-o pretty` (a human-friendly table) and also accept `-o json` and `-o yaml`. `workflow get`, `schema get`, `event get` and `translation get` default to `-o json`, accept `-o yaml`, and reject `-o pretty`; `template get` defaults to `-o json` and also accepts `yaml` and `pretty`. `list` commands return every item unless `--limit` is given; when `--limit` leaves items out, a note on stderr gives the total and the next `--offset` (`-o json` stays a plain array).
- `push`, `pull`, `commit`, `enable`, `disable`, `sync` and `generate-types` always print their result on stdout, whether or not it is a terminal: a header naming the workspace, host and profile, one line per item with its status, any warnings, and a summary. Statuses: `created` / `updated` (saved as draft; push first compares each item with the workspace's draft and sends only what differs), `pushed` (saved as draft; `sync`, which doesn't compare), `committed` (live), `unchanged` (nothing differed from the workspace's draft so nothing was sent, or with a commit the draft already matched live), `skipped` (not sent; the detail says why: changed in the workspace since the last pull or push and not locally, or an English category translation file, which can't be pushed), `pulled`, `enabled` / `disabled` (workflows), `generated` (`generate-types`), `would-create` / `would-update` / `would-commit` / `would-enable` / `would-disable` (dry run), `failed`. With `-o json` the result is one JSON object with `command`, `workspace`, `host`, `profile`, `dry_run`, `ok`, `counts`, `items` and `warnings`.
- When stderr is not a terminal (piped, as in most agent and CI shells) or with `-o json`, log lines are hidden (pass `-v info` to see them; warnings still appear in the result) and an error is one JSON object on stderr with `error`, `code` and `hint`. When a run over several items fails, the error lists each failed item and its reason, also as `details.failures`.
- Exit codes: 0 success; 1 API error (including a definition the API rejects as invalid on commit, code `api-validation-failed`), or any failed item in a run over several items; 2 a check the CLI runs before calling the API (unreadable file, invalid JSON or JSON Schema), also for a run over several items whose failures were all such checks; 3 auth; 4 not found (a resource or the workspace); 5 rate limited; 64 invalid usage. A command on a single resource exits with that resource's code. `-q` hides info and warning lines, never the result.
- Workspace: `-w` beats `SUPRSEND_WORKSPACE`, which beats the active profile's `workspace`; the fallback is `staging`. Write commands warn when they fall back to `staging`, and check that the workspace exists before writing (a typo fails with `unknown workspace` and a did-you-mean hint, exit 4). Set `SUPRSEND_REQUIRE_WORKSPACE=1` to make that fallback an error for writes (and to make `sync` require `--from` and `--to`). Run `suprsend whoami --check -w <workspace>` to see the profile, host and workspace commands will use; always name the workspace, since with none set the check covers the token only and the fallback `staging` may be someone else's workspace. The profile comes from `--profile`, else `SUPRSEND_PROFILE`, else the config file's active profile (`profile use`), so a project can pin its own profile without switching everyone's. The service token comes from `--service-token`, else `SUPRSEND_SERVICE_TOKEN`, else the profile. An invalid-token error names the host and where it and the token came from: a token only works on the host it was issued for.
- `push --dry-run` is a preview: it reads the workspace (never writes), makes the same comparison as a real push, and reports each item as `would-create`, `would-update`, `unchanged` or `skipped` (with `--commit`, an item with nothing to send is `would-commit` when its draft differs from live, and `unchanged` when the draft is already live, as in a real run); a conflict is `failed` with a non-zero exit code, as in a real run. `category push --dry-run` names the categories that would be removed. It needs a working token and an existing workspace, and it is not a server-side validation: a definition the API would reject is only caught by the real push or commit. On `commit`, `enable` and `disable`, `--dry-run` calls nothing and checks nothing: it only echoes `would-commit` / `would-enable` / `would-disable`. `sync --dry-run` is a preview too: it reads both workspaces, compares every asset with the destination, and changes neither the destination nor the local sync directory.
- Confirmation prompts (commit, `push --commit`, `sync`, `workflow disable`) only appear when stdin is a TTY, and read a whole line: answer `n` or `y` followed by Enter. In non-interactive shells (CI, agents) these commands proceed immediately without asking, even without `--force`, so check the target with `suprsend whoami --check -w <workspace>` first (name the workspace you are about to write to).
- Workflow and template pull and push keep `.suprsend-state.json` in the asset directory (commit it with the files): per API host and workspace, what each item looked like at the last pull or push. Push sends only what changed locally, skips what changed only in the workspace (a stale copy never overwrites a dashboard edit), and fails on items changed on both sides (code `api-conflict`); `--overwrite` pushes the local copy anyway. The CLI ignores every file and directory whose name starts with a dot when reading asset directories.
- Committing when the draft already matches live is not an error: `commit`, `push --commit` and `sync` report `unchanged` and exit 0, so re-running them is safe.
- Requests are retried up to twice when the connection drops or the API answers 429, 502, 503 or 504. If a commit loses its connection on every attempt, the error says the commit status is unknown; run the same command again, and it reports `unchanged` if the commit went through. A category push is the exception: it is sent once, never retried (a second attempt would be refused as a changed draft). If its connection drops, the error says the push or commit status is unknown; run the same command again, and it reports `unchanged` if it was saved.
- `sync` pushes **and commits** every synced asset in the destination (default `--to production`), so the changes go live immediately.
- To give an AI tool direct access to SuprSend, use the hosted MCP server at `https://mcp.suprsend.com/mcp` (sign in with a SuprSend account; for Claude Code: `claude mcp add --transport http suprsend https://mcp.suprsend.com/mcp`) or the `suprsend/claude-plugin` / `suprsend/agent-plugin` plugins. The CLI no longer includes an MCP server: `start-mcp-server` has been removed.
- The `profile` command and its subcommands (add, list, modify, remove, use) are only needed for self-hosted/BYOC SuprSend instances, managing multiple accounts, or setting a default workspace (`profile modify --name <p> --workspace <ws>`). SaaS users do not need them. To switch between workspaces within the same account, use the `--workspace` flag or `SUPRSEND_WORKSPACE`.

## Available Commands

- [`suprsend category`](references/suprsend_category.md) - Manage preference categories
- [`suprsend category commit`](references/suprsend_category_commit.md) - Publish the workspace's draft preference categories to live
- [`suprsend category list`](references/suprsend_category_list.md) - List the preference categories in a workspace, one row per category
- [`suprsend category pull`](references/suprsend_category_pull.md) - Download preference categories and their translations to local files
- [`suprsend category push`](references/suprsend_category_push.md) - Replace a workspace's draft preference categories with the local file (--commit to go live)
- [`suprsend category translation`](references/suprsend_category_translation.md) - Manage preference category translations
- [`suprsend category translation list`](references/suprsend_category_translation_list.md) - List the locales that have preference category translations
- [`suprsend category translation pull`](references/suprsend_category_translation_pull.md) - Download preference category translations, one file per locale
- [`suprsend category translation push`](references/suprsend_category_translation_push.md) - Upload preference category translations (they go live at once)
- [`suprsend completion`](references/suprsend_completion.md) - Generate the autocompletion script for the specified shell
- [`suprsend completion bash`](references/suprsend_completion_bash.md) - Generate the autocompletion script for bash
- [`suprsend completion fish`](references/suprsend_completion_fish.md) - Generate the autocompletion script for fish
- [`suprsend completion powershell`](references/suprsend_completion_powershell.md) - Generate the autocompletion script for powershell
- [`suprsend completion zsh`](references/suprsend_completion_zsh.md) - Generate the autocompletion script for zsh
- [`suprsend env`](references/suprsend_env.md) - Show the environment variables the CLI reads and the settings in use
- [`suprsend event`](references/suprsend_event.md) - Manage events
- [`suprsend event get`](references/suprsend_event_get.md) - Print an event by its name
- [`suprsend event list`](references/suprsend_event_list.md) - List the events in a workspace
- [`suprsend event pull`](references/suprsend_event_pull.md) - Download events from a workspace to local files
- [`suprsend event push`](references/suprsend_event_push.md) - Create or update events in a workspace from local files (takes effect at once)
- [`suprsend generate-types`](references/suprsend_generate-types.md) - Generate type definitions from JSON Schema
- [`suprsend generate-types dart`](references/suprsend_generate-types_dart.md) - Generate Dart types from JSON Schema
- [`suprsend generate-types go`](references/suprsend_generate-types_go.md) - Generate Go types from JSON Schema
- [`suprsend generate-types java`](references/suprsend_generate-types_java.md) - Generate Java types from JSON Schema
- [`suprsend generate-types kotlin`](references/suprsend_generate-types_kotlin.md) - Generate Kotlin types from JSON Schema
- [`suprsend generate-types python`](references/suprsend_generate-types_python.md) - Generate Python types from JSON Schema
- [`suprsend generate-types swift`](references/suprsend_generate-types_swift.md) - Generate Swift types from JSON Schema
- [`suprsend generate-types typescript`](references/suprsend_generate-types_typescript.md) - Generate TypeScript types from JSON Schema
- [`suprsend profile`](references/suprsend_profile.md) - Manage saved profiles (service token, API URLs, default workspace)
- [`suprsend profile add`](references/suprsend_profile_add.md) - Add a profile (service token, API URLs, default workspace)
- [`suprsend profile list`](references/suprsend_profile_list.md) - List all profiles
- [`suprsend profile modify`](references/suprsend_profile_modify.md) - Change a profile's token, URLs or default workspace
- [`suprsend profile remove`](references/suprsend_profile_remove.md) - Remove a profile
- [`suprsend profile use`](references/suprsend_profile_use.md) - Set the active profile
- [`suprsend schema`](references/suprsend_schema.md) - Manage trigger payload schemas
- [`suprsend schema commit`](references/suprsend_schema_commit.md) - Publish a schema's draft to live
- [`suprsend schema get`](references/suprsend_schema_get.md) - Print a schema record (its JSON Schema is under json_schema)
- [`suprsend schema list`](references/suprsend_schema_list.md) - List the trigger payload schemas in a workspace
- [`suprsend schema pull`](references/suprsend_schema_pull.md) - Download schemas from a workspace to local files
- [`suprsend schema push`](references/suprsend_schema_push.md) - Upload local schemas to a workspace as drafts (--commit to go live)
- [`suprsend sync`](references/suprsend_sync.md) - Copy assets from one workspace to another and make them live there
- [`suprsend template`](references/suprsend_template.md) - Manage templates
- [`suprsend template commit`](references/suprsend_template_commit.md) - Publish a template's draft to live
- [`suprsend template get`](references/suprsend_template_get.md) - Print a template's fields, variants and mock data
- [`suprsend template list`](references/suprsend_template_list.md) - List templates for a workspace
- [`suprsend template pull`](references/suprsend_template_pull.md) - Download templates and their variants from a workspace to local files
- [`suprsend template push`](references/suprsend_template_push.md) - Upload local template files to a workspace as drafts (--commit to go live)
- [`suprsend translation`](references/suprsend_translation.md) - Manage template translation files
- [`suprsend translation commit`](references/suprsend_translation_commit.md) - Publish all draft template translation changes to live
- [`suprsend translation get`](references/suprsend_translation_get.md) - Print one template translation file (strings are under content)
- [`suprsend translation list`](references/suprsend_translation_list.md) - List the template translation files in a workspace
- [`suprsend translation pull`](references/suprsend_translation_pull.md) - Download template translation files to a local directory
- [`suprsend translation push`](references/suprsend_translation_push.md) - Upload template translation files to a workspace as drafts (--commit to go live)
- [`suprsend version`](references/suprsend_version.md) - Print the CLI version
- [`suprsend whoami`](references/suprsend_whoami.md) - Show which profile, host and workspace commands will use
- [`suprsend workflow`](references/suprsend_workflow.md) - Manage workflows
- [`suprsend workflow commit`](references/suprsend_workflow_commit.md) - Publish a workflow's draft to live
- [`suprsend workflow disable`](references/suprsend_workflow_disable.md) - Disable a workflow
- [`suprsend workflow enable`](references/suprsend_workflow_enable.md) - Enable a workflow
- [`suprsend workflow get`](references/suprsend_workflow_get.md) - Print a workflow's definition
- [`suprsend workflow list`](references/suprsend_workflow_list.md) - List workflows for a workspace
- [`suprsend workflow pull`](references/suprsend_workflow_pull.md) - Download workflows from a workspace to local files
- [`suprsend workflow push`](references/suprsend_workflow_push.md) - Upload local workflow files to a workspace as drafts (--commit to go live)
- [`suprsend workspace`](references/suprsend_workspace.md) - List the workspaces a service token can reach
- [`suprsend workspace list`](references/suprsend_workspace_list.md) - List the workspaces the service token can reach

See [references/suprsend.md](references/suprsend.md) for root command flags.

Run `suprsend --help` or `suprsend <command> --help` for full usage details.
