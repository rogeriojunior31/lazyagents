# Skills

A skill is a folder with a `SKILL.md`: instructions an agent loads when the task matches its description. Each agent reads skills from its own directory, so the same skill usually ends up copied in several places. lazyagents keeps one copy in a central library and makes it visible to each agent through a symlink, so you install and update a skill once and choose per agent where it is enabled. The Skills tab shows this as a skill × agent matrix, and the same operations are available from the CLI.

![The Skills matrix: per-agent activation, the document reader, filtering and a batch destination review](../assets/demos/skills.gif)

[Open the original-resolution video](../assets/demos/skills.mp4).

## Concepts

**Library.** The folder where lazyagents keeps the skills it manages: `~/.local/share/lazyagents/skills/` by default, or `libraryDir` in `config.yaml` (see [Configuration](#configuration)). Each skill is one subfolder, named after the skill.

**Activation creates a directory link.** Enabling a skill in an agent links `<agent skills dir>/<skill> → <library>/<skill>` using a junction on Windows or a symlink on other platforms. Disabling removes the link. Since the agent reads the library folder through the link, editing or updating a skill applies to every agent at once. Where each agent reads its skills is in the [agent reference](../reference/agents.md#skills).

**Local skills.** A skill that lives in an agent's directory as a real folder, or as a symlink created by another tool, is *local*: lazyagents shows it, but never deletes or disables it. To manage it, *adopt* it into the library (see [Adopt local skills](#adopt-local-skills)).

**Shared directories.** `~/.agents/skills` is read by Codex, Gemini CLI, OpenCode, Pi and Crush. Enabling a skill for one agent only shows it to that agent: lazyagents links it in the agent's own directory (`~/.codex/skills`, `~/.gemini/skills`…). Only when the skill is enabled for every installed agent that reads `~/.agents/skills` does it become a single link there; disabling it for one of them moves it back to the own directory of each agent that keeps it. The exception is `~/.claude/skills`, Claude Code's own directory, which OpenCode and Crush also read: a skill enabled for Claude Code shows up in them too.

**Matrix markers.** Each cell of the matrix shows the skill's state in one agent:

| Marker | Meaning |
|---|---|
| `●` | enabled by lazyagents (a symlink in this agent's own directory) |
| `◆` | visible through another agent's directory (OpenCode reading `~/.claude/skills`); it cannot be toggled for this agent alone |
| `▪` | local: real content lazyagents does not manage |
| `○` | not visible to this agent |

**Profiles.** A profile is a named snapshot of the matrix: which library skills are enabled in which agents. Applying one brings the matrix back to that state, for example to switch between a "work" and a "personal" set.

**Backups.** Before a skill folder is removed, replaced, restored over, adopted or migrated, lazyagents writes a `.tar.gz` of it to `~/.local/share/lazyagents/backups/`. The 20 newest backups of each skill are kept.

## In the TUI

The matrix has one row per skill and one column per installed agent that has a skills directory. `←`/`→` pick the agent column; the selected skill's detail (description, source, per-agent state and lint warnings) shows beside or below the table. The complete list of keys is in the [key reference](../reference/keys.md#skills-tab), and `?` shows it inside the TUI.

### Browse and read

On an empty installation, the matrix shows **Get started** with the next actions. Press `i`, or choose `skills install` from `:`, to import a GitHub source, local folder or zip. Review the discovered skills, choose agent destinations to enable the new copies, then review and confirm the import. Library-only is a valid choice; afterwards select the library skill, choose an agent column with left/right and press space to enable it. With no compatible agent detected, install its CLI and use `agents refresh` before choosing a destination.

Use `R` or `skills sources` to register reusable repositories, or `S`/`skills search` to search GitHub on request. Opening these inputs does not fetch anything. A local skill already found in an agent is visible there; `o` backs it up, adopts it into the library and replaces that local folder with a managed link. It does not need a second enable in the original agent. Select other agent columns to enable the library copy there. Presentation preferences are available through [settings](../configuration.md#edit-preferences-from-the-tui), independently of installation.

Move through the inventory and type `/` to search name, description, folder/path and recorded source (including repository and source subfolder). Matching is fuzzy and case-insensitive; for example, search a purpose such as `database` or a repository name such as `everything-claude-code`. Press `enter` to keep the query, including when no rows match; `esc` clears text search while retaining state filters. `enter` opens the `SKILL.md` rendered as Markdown; inside the reader, `e` opens it in your editor and `esc` goes back. `r` rescans the library and the agents' directories. The tab counter covers the full inventory; the matrix also counts visible local rows outside the library.

### Combine text and state filters

Press `f` to choose a small fixed set of filters. `↑/↓` selects a field and `←/→` or `space` cycles its value. Location includes the whole inventory, library only or local only. Agent includes any activation state, enabled anywhere, nowhere enabled or enabled in a specific installed agent; local and shared visibility count as enabled. Metadata can include everything or only invalid frontmatter/lint issues. Updates can include everything, available updates, locally edited, up to date or unchecked/unknown.

`enter` applies these filters together with the text query; `esc` cancels the draft. `r` inside the panel resets draft state filters while preserving text. `F` from the matrix clears both text and state filters. The header shows visible/total counts and active state filters. Selection follows the same folder when it remains visible, including when display names repeat; otherwise it moves to a valid visible row, and an empty result has no actionable selection. Details always follow that row.

Filters use the loaded scan and cached lint only: typing and changing filters do not read files, clone repositories or make network requests. `r` from the matrix rescans metadata/activation while preserving filters. Update filters use the last explicit `U` check, which can be stale; unchecked/unknown also covers skills without a usable Git check. Updating a skill invalidates cached update states; run `U` again when needed. An empty update filter does not prove the inventory is up to date.

Filters change visible rows and prune hidden marks. Use the [selected-row workflow](#act-on-selected-rows) for filtered bulk actions. `space`, `a`, `x`, `u` and `d` still act on the selected visible skill. `A` (adopt all), `U` (check/update all Git skills) and saved profile operations keep their full-inventory scope, as shown in their existing confirmations. See [profiles](#profiles) before saving or applying a matrix.

### Act on selected rows

Use `m` or click a row's checkbox to mark its folder. `v` replaces the selection with every row matching the current text/state filters, including rows off screen; `V` clears it. The header distinguishes selected, visible and total counts. Changing filters or reloading automatically unmarks hidden or removed rows; clearing filters does not restore those marks. To select the whole inventory, clear filters with `F`, then use `v`.

Press `c` to open **Selected skill actions**. Choose enable, disable, update or remove. For activation, the initial destination is the current agent column: toggle individual agents in the panel, select all with `a` or none with `x`. At least one destination is required. `enter` opens a confirmation listing every canonical folder, selected/visible/total counts and agent destinations. The reviewed folders and agent paths are frozen; a later scan cannot add rows or destinations. Cancelling returns to the draft without writes. Existing single-row keys remain single-row actions even when rows are marked.

Enable/disable applies only to the listed skill/agent pairs, preserving other activation states where native readers allow it. Shared links may move to retain visibility; an agent that also reads another agent's own folder can still see its skills, as explained under [shared directories](#concepts). Local folders and foreign links remain protected.

Update and remove act on the selected **library copies**, affecting every agent reading those copies, rather than a chosen subset of agents. The confirmation makes that scope explicit. Updates fetch the recorded Git sources, show file differences and confirm the exact staged replacements; local edits, missing install hashes, non-Git skills and external library links are skipped. A changed recorded source requires a new review. Removal archives each library copy before deleting it and its managed links; failed link cleanup keeps the library copy for retry. Neither operation deletes local/foreign agent copies. The persistent [bulk report](#bulk-results) identifies each skill/agent pair, or skill/library operation, and retries only failed entries when offered. Updates require a fresh diff review before another attempt.

### Enable and disable

- `space` toggles the selected skill in the agent under the cursor (`←/→` picks the column).
- `a` enables the skill in every installed agent that has a skills directory; `x` disables it everywhere lazyagents manages it.

A cell marked `▪` or `◆` cannot be toggled from its column: the toast explains why (adopt a local skill with `o`, or use `x` for a skill that reaches the agent through another agent's directory). Only library skills can be enabled.

### Install from GitHub, a folder or a zip

Press `i` and type a source:

- `owner/repo` or any git URL (`https://…`, `git@…`, `….git`): cloned with `git clone --depth 1` into a temporary folder, so `git` must be in `PATH`.
- A path to a `.zip` file.
- A local folder (`~` is expanded).

lazyagents looks for every folder with a `SKILL.md`, at any depth. If the source root has one, the source itself is the skill. `.git`, `node_modules` and `vendor` are skipped; when two folders have the same name, the one outside hidden directories and closest to the root wins. A picker lists what was found even for a single skill. Skills start checked and hooks unchecked: `space` toggles one entry, while `a` toggles skills only and preserves each hook's individual choice. `enter` advances to destinations; `esc` cancels and cleans a staged clone or zip.

The destination step offers **Library only** or explicit installed agents. Use `space` to toggle a destination, `a` for all/none and `0` for library only. `tab` switches between entries and destinations; `esc` from destinations returns to entries. `enter` reviews the exact selected skills/hooks and agent names, then asks for confirmation with No selected by default. Cancelling that confirmation returns to destinations without writing files or preferences. Busy discovery/install steps block duplicate submissions.

The first install defaults to library only. A confirmed skill install remembers the explicit destination IDs in `skills.installTargets` in `config.yaml`; later installs preselect only those still installed and capable. Unavailable saved IDs produce source warnings and do not expand to other agents. Selecting library only explicitly remembers an empty list. Hooks-only imports leave the skill preference unchanged. This preference does not apply to CLI installs or batch actions.

Installing copies the chosen skills into the library and records their source in `.origin.json`, then activates only newly installed skills in the reviewed destinations through the existing placement operation. Library only creates no activation links; agents reading the library directory directly still see its contents. Native shared readers have the same [shared-directory constraints](#concepts) as the matrix. A name already in the library fails without overwriting or activating that existing copy; other selected entries continue.

The persistent report separates `install`, `import hook` and skill/agent activation outcomes. Failed activation keeps the installed files; `r` confirms retrying only failed activation pairs or preference saves, without downloading/copying the source or importing hooks again. Copy/import failures remain visible and require fixing the source/collision and starting a new install. Preference save failures do not undo installation or activation, and malformed config is preserved. Dismiss the report to adjust activation in the matrix.

**Marketplaces.** When the source has a Claude Code marketplace manifest (`.claude-plugin/marketplace.json`) that declares skills, lazyagents reads the manifest instead of scanning, and the picker prefixes each skill with the name of its plugin. Plugins whose source is another repository or a package are not fetched; they show up as notes in the picker.

**Hooks in the same source.** If the source ships `hooks/hooks.json` (the Claude Code plugin format), its hooks appear in the same picker, unchecked, because a hook runs a third-party command on every agent event. Mark each hook individually. Selected hooks are imported into the hook library only; skill destinations never enable them in agents. See the [hooks guide](hooks.md).

### Saved source repositories

Press `R` or choose `skills sources` in the palette to manage your repository list. ECC is one optional source; none is registered, scanned or downloaded automatically. Add a unique name, Git URL (or `owner/repo`), optional branch/tag and optional subfolder. Saving a descriptor performs local validation, including Git ref syntax, without fetching it. Edit a descriptor to change future scans; the name stays fixed. Remove a descriptor after confirmation to forget it while keeping all installed skills and links.

`enter` scans only the chosen repository, cloning it once at the requested branch/tag and resolving its commit. Empty ref follows the remote default branch. Branches and tags are supported; arbitrary commit expressions are not. Ref existence and the observed commit are checked by Git, without signature verification or an immutable pin: a branch or tag moved upstream can change on a later explicit scan/update. Subfolders use forward slashes and must stay inside the repository, including after resolving symlinks. The scan reuses marketplace discovery or ordinary nested `SKILL.md` discovery within that scope; external marketplace repositories are still not fetched.

The source list keeps each descriptor's last attempt, commit/count or error **for the current session only**. Reloading the list reads config without fetching repositories. Scroll details to read long URLs/errors. Successful scanning opens the same entry/destination/review flow as direct installation; cancelling cleans the clone and returns to sources. Same-name skills remain separate rows with source paths and a `!` marker. Select one path per destination name before continuing; colliding selections are blocked, and the service also refuses arbitrary first-winner installation. Existing library names are never overwritten or activated by a collision.

Installed skills retain their own URL, branch/tag, observed commit and exact repository-relative path in `.origin.json`. Editing/removing a saved source never changes those fields. Updates and update checks use the installed URL/ref, not the current descriptor; update checks group by both URL and ref. Named-source updates refuse a missing recorded path instead of substituting another same-name folder. Older origin files remain readable with their existing discovery behavior. The detail pane shows ref, commit and source path; `list --json` adds optional `ref` and `revision` fields. Source lists are stored under [`skills.sources`](../configuration.md#skills), independently of install destination preferences.

### Search GitHub

`S` searches GitHub code for `SKILL.md` files that contain your term and lists the repositories found, with their descriptions. `enter` on a result starts the install flow above for that repository. The search goes through `gh api`, so it needs the [GitHub CLI](https://cli.github.com/) installed and logged in. It only runs when you ask for it.

### Create and edit

`n` asks for a name in kebab-case (lowercase letters, digits and hyphens, at most 64 characters) and creates `<library>/<name>/SKILL.md` from a template with `name` and `description` filled in. `e` opens the selected skill's `SKILL.md` in `$EDITOR` (`vi` if unset), suspending the TUI until the editor exits.

### Adopt local skills

`o` adopts the selected local skill: its folder is copied into the library, the original is backed up, and the original is replaced by a symlink to the library copy. The agent keeps seeing the skill, and the other agents can now enable it. `A` adopts every local skill at once, after a confirmation that lists them.

A skill that is a symlink created by another tool cannot be adopted: manage it with the tool that created it. A name that already exists in the library is refused too.

### Update from source

Skills installed from a git source can be updated; skills from a zip, a folder or created by hand cannot.

- `u` fetches the selected skill's recorded URL/ref and opens **Review skill updates**. It can explicitly replace local edits or a missing hash baseline after the diff and final confirmation.
- `U` checks every Git skill in the full inventory, sharing one clone per URL/ref. Selected-row update (`c`) opens the same review for only the marked folders. Bulk replacements skip local edits, missing baselines and failed checks.

The review separates local edits and upstream changes using the saved install hash; without it, the baseline is explicitly unknown. `←/→` changes the reviewed item and `↑/↓` or `pgup/pgdn` scrolls its source identity, changed files and local-to-upstream diff. The preview lists up to 200 changed files and about 24 KiB of diff; individual text files over 8 KiB, binary/invalid UTF-8 files, long lines and long diffs are labeled as omitted/truncated. Hidden files are excluded from comparison and upstream replacement. Hash validation still covers all visible regular files and distinguishes binary file boundaries. Existing install baselines remain readable; a successful install/update records the current fingerprint.

`enter` reviews the eligible replacement scope, then a final confirmation defaults to No. Application uses the exact staged revision shown, without downloading again. Before each replacement, lazyagents rechecks local content, recorded origin and staging, saves a backup and prepares files plus origin metadata before swapping the library folder. A local/origin change since review is refused, including for an explicit single-skill replacement. Agent links keep pointing at the same library path.

Clone, extraction, discovery, update checks and update application show source/item progress and accept `esc` to cancel. Wait for cleanup before starting another action. Cancelling before replacement leaves that skill unchanged; an atomic folder swap already started finishes, and earlier completed items retain their backups. A persistent report lists applied, skipped and failed updates. Failed/cancelled replacements require a fresh `u`/`U` or selected-row review, so a retry never silently replaces files using a stale diff. Dismissing a review or picker and normal shutdown clean staged clones/archives; cancelled Git/search processes and their children are stopped. Confirmed installation/activation retains its existing result/retry flow.

### Profiles

`p` opens the profile list:

- `s` saves the current matrix as a profile. Only the enablements lazyagents controls are recorded: local skills and skills seen through another agent's directory are left out.
- `enter` on a profile shows what applying it would change (`+` enable, `−` disable, per skill and agent) and asks for confirmation.
- `d` deletes the selected profile after a confirmation. Skills stay enabled as they are.

Applying a profile enables each listed library skill in the agents the profile names and disables the other library skills where lazyagents enabled them. Local skills are never touched. A profile that names a skill no longer in the library is refused. The confirmation identifies canonical folders, including skills with the same display name. If the profile, inventory or agent destinations change after the preview, application is refused; preview it again. Input stays blocked while application runs.

Profiles are stored in `~/.local/share/lazyagents/profiles.json`.

### Backups and restore

`B` or `: skills backups` opens all skill backups, newest first, including skills removed from the library. `b` opens backups of the selected skill; without a selection it opens all backups too. This works after removing the last skill and reopening an empty library, including legacy folder names containing dots.

Each row shows the original folder name and local date. Press `/` to filter by name or date (`YYYY-MM-DD`); query words must all match, ignoring case. `enter` applies the filter, then another `enter` asks to restore the selected archive. `esc` while editing clears the filter; outside the filter it returns to Skills. Cancelling a restore keeps the filtered list open.

The current folder, if any, is backed up before being replaced, so a restore can itself be undone. The backup is unpacked to a temporary folder and checked before the current folder is swapped out, so a corrupt backup leaves the skill as it was. Restoring recovers library files only: existing agent links keep working, but links removed when deleting a skill are not recreated. Enable the restored skill explicitly where you want it.

The CLI provides the same inventory through [`backups`](../reference/cli.md#backups), including JSON output, and restores an exact listed archive filename or path through [`restore`](../reference/cli.md#restore).

### SKILL.md lint

Every skill is checked against the [Agent Skills](https://agentskills.io) format, and problems show in the detail panel and in `lazyagents doctor`:

- `name` is present, in kebab-case and equal to the folder name;
- `description` is not empty and has at most 1024 characters;
- there are instructions after the frontmatter.

A `SKILL.md` whose frontmatter cannot be parsed is flagged as invalid instead.

## Bulk results

Enabling/disabling a skill in all agents and applying a skill profile show `succeeded`, `failed` and `skipped` agent results. Local/foreign copies are preserved, unavailable agents are skipped, and state is scanned again after every attempt. Some links may already have changed when another path fails; old links remain until replacement links can be created safely.

The report remains until dismissed. Scroll it, use `r` to confirm a retry of failed agent IDs only, `b` to open skill backups, or `esc`/`enter` to return to the refreshed matrix. Retry rescans current state and reads the saved profile again. Shared-link placement still runs together to preserve other agents' visibility; it can move shared links while keeping their requested state. See the [key reference](../reference/keys.md#skills-tab).

CLI bulk enable/disable and `install --all` print each agent's result to stderr, preserving existing exit codes and list JSON fields. Fix the failure and use `enable <skill> --agent <failed-id>` or `disable <skill> --agent <failed-id>` to retry only that agent. For `install --all`, retry activation with `enable`, without reinstalling the library skill. Activation changes links only: [skill archives](#backups-and-restore) restore library files, while `space` or CLI enable/disable adjusts visibility.


## From the CLI

The CLI covers the everyday operations. Every command is described in the [CLI reference](../reference/cli.md#list), and `lazyagents help <command>` prints the same text.

```sh
lazyagents install anthropics/skills            # install every skill in a repository
lazyagents install ./my-skills.zip --hooks      # also install the hooks it ships
lazyagents install anthropics/skills pdf docx   # only these skills from the repository
lazyagents install DietrichGebert/ponytail --all  # install and enable in every installed agent
lazyagents list                                 # skills, agent count, library or local
lazyagents enable pdf --agent claude-code       # enable in one agent
lazyagents disable pdf --agent codex
lazyagents enable pdf                           # every installed agent, like a in the TUI
lazyagents adopt my-notes --agent claude-code   # move a local skill into the library
lazyagents remove pdf                           # remove from the library, with backup
lazyagents skills backups --query pdf           # find backups even after removal
lazyagents skills backups --json
lazyagents skills restore pdf.20261017T120000.tar.gz  # use the exact filename from backups
lazyagents list --json | jq '.[] | select(.valid | not) | .dir'
```

`lazyagents skills <command>` retains the library command aliases above. Source scans, updates and profiles also have dedicated commands under `skills`; see [`help skills`](../reference/cli.md#skills) or `lazyagents skills help sources|updates|profiles` for the full syntax. GitHub registry search and creating a skill remain in the TUI.

### Scripted maintenance

`skills sources list --json` reads saved repository descriptors without fetching or detecting agents. `skills sources scan <name> --json` scans only that saved URL/ref/subdirectory and returns its commit, repository-relative entry paths, kinds, validity/collisions and notes. It installs nothing and does not update config/session scan status. The TUI source picker installs saved sources with their exact-path provenance; existing `install` remains the ad-hoc URL/folder/archive workflow.

`skills updates check [directory...] --json` reviews canonical library folder names, or all Git library skills when omitted. It reuses the TUI's bounded file diff, baseline evidence and origin/ref/exact-path rules. Status strings are `up_to_date`, `available`, `locally_edited`, `skipped` and `unknown`. The object contains `items` (always an array), a `review` token for the full selection, and one token per checked item. Each item includes source metadata, reviewed revision, visible local/remote hashes, `exact_path`, `baseline_known`, nullable `local_changed`/`upstream_changed`, changed `files`, bounded `diff` and an optional `error`. Without a usable baseline, change booleans are null. Failed checks return exit 1 and no usable token for that failed scope; healthy items can still be selected individually.

`skills updates apply <directory...> --review <token> --json` requires an explicit, exact selection. Use the full selection token for exactly those folders, or one item token to apply that folder alone. Apply stages again and compares the review identity before any replacement: changing the selection, local content, recorded origin, library location or upstream commit requires another check. Bulk skips local edits/missing baselines; `--replace-local` permits an explicit single-folder overwrite with the reviewed diff and a backup. It never bypasses a stale review. Unknown/duplicate folder names, display-name aliases and invalid flag scopes cause no writes.

```sh
lazyagents skills updates check --json > /tmp/skill-updates.json
review=$(jq -r '.items[] | select(.dir == "pdf") | .review' /tmp/skill-updates.json)
lazyagents skills updates apply pdf --review "$review" --json
lazyagents skills profiles save work
lazyagents skills profiles preview work --json > /tmp/skill-profile.json
review=$(jq -r '.review' /tmp/skill-profile.json)
lazyagents skills profiles apply work --review "$review" --json
```

`skills profiles list`, `show <name>`, `save <name>`, `preview <name>`, `apply <name> --review <token>` and `remove <name>` share the TUI profile services. Save records the current managed matrix and may overwrite that saved name. Show returns the saved specification; preview returns its name, specification, installed skill-capable destination IDs, canonical folder/display-name changes and review token. Apply uses the same **full matrix** scope as the TUI, including disabling managed activations omitted from the profile; local/foreign copies remain protected and native shared-reader constraints still apply. Unavailable IDs stay visible in the saved specification and are not activated. A profile/inventory/destination change since preview is refused. Legacy arrays remain readable and unrelated JSON metadata survives save/remove. Removing a missing profile is idempotent and never changes links.

All maintenance commands accept `--json`. Source/profile lists are arrays (including `[]` when empty); show returns `{name, spec}`; save/remove return `{name, action}`. Apply results contain `targets` with stable `id`, `outcome` (`succeeded`, `failed`, `skipped`), `detail`, `state`, and an optional operation-wide `error`. Exit 0 means no failed targets; exit 1 covers invalid arguments, failed checks, stale reviews, cancelled/partial writes and I/O failures. Preflight errors may leave stdout empty; diagnostics go to stderr, so scripts must check the exit status before consuming output. JSON shape stability does not make a review a credential or trust claim: the token binds content/scope, not permission.

Interrupting scans/checks/update application stops Git and its child processes and cleans staging. Completed replacements retain their backups, later items stay unchanged and another attempt needs a fresh check. No CLI maintenance command changes `skills.installTargets` or the saved source descriptors. Profile save/remove writes only `profiles.json`; profile apply adjusts activation through the existing placement service.

## Configuration

```yaml
# ~/.config/lazyagents/config.yaml
libraryDir: ~/.agents/skills
```

`libraryDir` moves the library. Setting it by hand only changes where lazyagents looks; the existing skills and the symlinks that point to them stay where they were. To move them too, use [`lazyagents migrate-library <dir>`](../reference/cli.md#migrate-library): it backs up and copies every skill, repoints the agents' symlinks, saves `libraryDir`, and only then removes the old copies. It refuses when a skill name already exists in the destination (symlinks included) or when one directory contains the other; resolve the conflict and run it again.

Pointing the library at `~/.agents/skills` makes every skill visible to Codex, Gemini CLI, OpenCode, Pi and Crush without any symlink, since they read that directory; the price is that they can no longer be enabled per agent. The other options are in the [configuration guide](../configuration.md).

## Files

| Path | Written when |
|---|---|
| `~/.local/share/lazyagents/skills/<name>/` | install, create, adopt, update, restore, remove |
| `~/.local/share/lazyagents/skills/<name>/.origin.json` | install and update: source type, URL or path, subfolder, content hash |
| each agent's skills directory | enable and disable (symlinks only), adopt (the original becomes a symlink), remove (links into the library) |
| `~/.local/share/lazyagents/backups/<name>.<timestamp>.tar.gz` | remove, update, adopt, restore, migrate-library (mode 0600, 20 per skill) |
| `~/.local/share/lazyagents/profiles.json` | saving a profile |
| `~/.config/lazyagents/config.yaml` | `migrate-library` (`libraryDir`) |

Git clones and extracted zips go to temporary folders. Install removes them after copying; source scans and CLI update checks/application clean them before returning, including on cancellation.

## Limits

- Linked hook manifests are skipped during source discovery, so commands are never read through a manifest outside the copied tree.
- Symlinks inside a skill folder are not copied on install, adopt or migrate, so a skill cannot pull in files from outside its folder. Zip entries that are symlinks or escape the archive root are skipped, and a zip over the limits fails the install before anything reaches the library: an entry over 64 MB, more than 512 MB uncompressed in total, or more than 10,000 entries.
- Windows creates directory junctions for skill activation on local NTFS drives, with ordinary write access to the agent's skills directory. Existing symlinks are still recognized.
- Hermes Agent's per-project skill dirs (`<project>/.hermes/skills`, after `hermes skills trust`) are not read; its `external_dirs` are.
- Skills bundled inside Claude Code plugins are not managed.
- The TUI does not watch the filesystem: press `r` after changing skill folders by hand.

Completed write attempts also appear in [Recovery history](recovery.md#recent-operation-history), including after restart. Inspect current state before retrying; clearing history keeps backups.

## Drafts, cancellation and results

Source forms keep their field values while moving with Tab/Shift+Tab. Escape asks before discarding changes; No keeps the current field and focus. A validation or save failure keeps the same draft for correction. New-skill and activation-profile name inputs also ask before discarding nonempty edits. Saving/creating/removing/restoring accepts one write at a time and blocks keyboard, paste and tab-header navigation until its result arrives.

Source discovery/search failures return to their original input with the source/query retained. Escape during a cancellable source/update operation waits for worker cleanup; an atomic replacement already started completes and completed targets keep their backups. Completed reports remain until dismissed. Loading a skill document, activation-profile list/preview or backup inventory owns input until completion, so another form or write cannot overlap that navigation. Late recovery navigation cannot replace an active draft. Opening skill backups suspends the report, and closing that inventory restores the same result; empty/unavailable backup inventories return to the result with a notice. Restoring a backup does not repeat the original operation. Actionable failures stay visible until another action or navigation.

Initial local scans show loading, then empty or failed inventory separately. A failed refresh retains previous skill rows with a stale label and an explicit reload path. Source-list reloads retain the selected source by identity and distinguish reading/failure from an empty list. These drafts and transient states live only in the current process; no draft journal or automatic replay is introduced.
