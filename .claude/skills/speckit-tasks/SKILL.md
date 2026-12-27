---
name: "speckit-tasks"
description: "Generate actionable, dependency-ordered backlog tasks for the feature based on available design artifacts. Use after the maintainer approves a plan, or when asked to split a plan into tasks."
argument-hint: "Optional task generation constraints"
compatibility: "Requires spec-kit project structure with .specify/ directory"
metadata:
  author: "github-spec-kit"
  source: "templates/commands/tasks.md"
  version: "1.5.1"
user-invocable: true
disable-model-invocation: false
---


## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Pre-Execution Checks

**Check for extension hooks (before tasks generation)**:
- Check if `.specify/extensions.yml` exists in the project root.
- If it exists, read it and look for entries under the `hooks.before_tasks` key
- If the YAML cannot be parsed or is invalid, do not skip silently: tell the user that `.specify/extensions.yml` could not be read (include the parser error) and that no hooks were checked, including any mandatory (`optional: false`) hooks registered there, then continue normally
- Filter out hooks where `enabled` is explicitly `false`. Treat hooks without an `enabled` field as enabled by default.
- For each remaining hook, do **not** attempt to interpret or evaluate hook `condition` expressions:
  - If the hook has no `condition` field, or it is null/empty, treat the hook as executable
  - If the hook defines a non-empty `condition`, skip the hook and leave condition evaluation to the HookExecutor implementation
- When constructing command invocations from hook command names, replace dots (`.`) with hyphens (`-`). For example, `speckit.git.commit` → `/speckit-git-commit`.
- For each executable hook, output the following based on its `optional` flag:
  - **Optional hook** (`optional: true`):
    ```
    ## Extension Hooks

    **Optional Pre-Hook**: {extension}
    Command: `/{command}`
    Description: {description}

    Prompt: {prompt}
    To execute: `/{command}`
    ```
  - **Mandatory hook** (`optional: false`):
    ```
    ## Extension Hooks

    **Automatic Pre-Hook**: {extension}
    Executing: `/{command}`
    EXECUTE_COMMAND: {command}

    Wait for the result of the hook command before proceeding to the Outline.
    ```
    After emitting the block above you MUST actually invoke the hook and wait for it to finish before continuing. Run it the same way you would run the command yourself in this agent/session (the invocation may differ from the literal `{command}` id shown above, e.g. a skills-mode agent runs it as `/skill:speckit-...` or `$speckit-...`). Emitting the block alone does not run the hook.
- If no hooks are registered or `.specify/extensions.yml` does not exist, skip silently

## Outline

1. **Setup**: Run `SPECIFY_FEATURE_DIRECTORY=specs/NNN-name .specify/scripts/bash/setup-tasks.sh --json` from repo root and parse FEATURE_DIR, TASKS_TEMPLATE_CONTENT, TASKS_TEMPLATE, and AVAILABLE_DOCS list. `FEATURE_DIR` and `TASKS_TEMPLATE` must be absolute paths when provided. `AVAILABLE_DOCS` is a list of document names/relative paths available under `FEATURE_DIR` (for example `research.md` or `contracts/`). For single quotes in args like "I'm Groot", use escape syntax: e.g 'I'\''m Groot' (or double-quote if possible: "I'm Groot").
   - Name the feature in the call: `SPECIFY_FEATURE_DIRECTORY` is the feature's directory, such as `specs/002-log`. Take it from what the user named, or else from the `--ref` of the task to its spec, as [Name the feature](#name-the-feature) says. The script stops without it in a new worktree.
   - **Approval**: The maintainer has approved plan.md, and its constitution check passes. If not, stop and ask. If a decision that research.md links is still proposed, set it with `tools/backlog decision accept decision-N`. One the maintainer turned down gets `tools/backlog decision reject decision-N`. One that replaces an earlier decision also gets `tools/backlog decision supersede decision-M --with decision-N`, where M is the earlier one. Then tick "The maintainer approved the plan" on the feature's [Shape task](../next-task/SKILL.md#the-shape-task), with `tools/backlog task edit lens-N --check-ac <index>`.
   - **No open "Shape ..." task**: The feature was split before, or it is older than this flow. This run then only adds tasks. It ticks nothing and writes no plan of tasks, and each new task says its own purpose, and the checkpoint or test it is checked against. The tasks go [with the work at hand](../next-task/SKILL.md#a-task-for-later), or without any on a branch `tasks-NNN-name` and a few words, with a pull request of their own. Skip steps 7 and 9.
   - **Tasks that exist**: List every task that refers to the spec, also those outside its milestone, with the command by reference in [The tasks of one feature](#the-tasks-of-one-feature).
     Add what is missing, never a second copy. A task of the feature that exists already, such as a finding from `/speckit-checklist`, is part of the draft too: name it with its id, before the phases. It keeps the label `finding` and gets no phase label, because findings come first. Then read `tools/backlog draft list --plain`: drafts are work waiting for its moment. If this plan brings that moment, promote the draft in step 6 with `tools/backlog draft promote`. Make it wait on the right task and refer to the spec, with `tools/backlog task edit lens-N --add-dep lens-M --add-ref specs/NNN-name/spec.md -m "NNN-name"`.

2. **Load design documents**: Read from FEATURE_DIR:
   - **Required**: plan.md (tech stack, libraries, structure), spec.md (user stories with priorities)
   - **Optional**: data-model.md (entities), contracts/ (interface contracts), research.md (decisions), quickstart.md (test scenarios)
   - **IF EXISTS**: Load `.specify/memory/constitution.md` for project principles and governance constraints
   - Note: Not all projects have all documents. Generate tasks based on what's available.

3. **Execute task generation workflow**:
   - Load plan.md and extract tech stack, libraries, project structure
   - Load spec.md and extract user stories with their priorities (P1, P2, P3, etc.)
   - If data-model.md exists: Extract entities and constrained fields, including constraints encoded in field types, and map to user stories
   - If contracts/ exists: Map interface contracts to user stories
   - If research.md exists: Extract decisions for setup tasks
   - Generate tasks organized by user story (see Task Generation Rules below)
   - Generate dependency graph showing user story completion order
   - Create parallel execution examples per user story
   - Validate task completeness (each user story has all needed tasks, independently testable)
   - If data-model.md has constrained fields: Verify every constrained field has an explicit, resolving citation to `data-model.md` and its `Entity.field` in at least one implementing task; correct missing or unresolved citations before showing the tasks

4. **Draft the tasks**: The draft is what you show in step 5. There is no tasks.md: what is approved becomes tasks in step 6 and the plan of tasks in step 7. Use TASKS_TEMPLATE_CONTENT (from the JSON output above) as the structure. For compatibility with older setup scripts that omit TASKS_TEMPLATE_CONTENT, read TASKS_TEMPLATE instead. Fill with:
   - Correct feature name from plan.md
   - Phase 1: Setup tasks (project initialization)
   - Phase 2: Foundational tasks (blocking prerequisites for all user stories)
   - Phase 3+: One phase per user story (in priority order from spec.md)
   - Each phase includes: story goal, independent test criteria, tests (if requested), implementation tasks
   - Final Phase: Polish & cross-cutting concerns
   - All tasks must follow the strict backlog format (see Task Generation Rules below)
   - Clear file paths for each task
   - Dependencies section showing story completion order
   - Parallel execution examples per story
   - Implementation strategy section (MVP first, incremental delivery)

5. **Show the draft and wait**: Show the maintainer every task (title, phase, story, file paths, criteria, what waits on what), the dependencies section, the parallel examples, and the implementation strategy. Name the tasks in the backlog that look the same, because somebody else may have made them. Wait for their yes. No answer is not a yes. Until then, write nothing.

6. **Create the tasks**: Create what they approved with `tools/backlog task create`, in execution order, so that each `--dep` can name an id the tool has already given. A question that is still open on the "Shape ..." task and blocks one of the new tasks moves there: ask it on the new task, and answer the old one with the id of that task.

7. **Write the plan of tasks**: What the tasks do not hold goes into one backlog document for the feature, described in [The plan of tasks](#the-plan-of-tasks). Its structure is that of the template: for each phase its purpose or goal, its independent test, its tasks and its checkpoint, then the dependencies, the parallel examples, the implementation strategy and the notes, as approved. The feature's tasks that existed already come before the phases. Each task is its id and title, with no state, no checkbox and no copy of its criteria. Leave out the parts of the template that explain how to fill it. Write the text to a file outside the repository. Then create the document, and link every task and the "Shape ..." task to it in one call:

   ```sh
   tools/backlog doc list --search "Plan of tasks: NNN-name" --plain
   tools/backlog doc create "Plan of tasks: NNN-name" -l plan-of-tasks -c "$(cat <file>)"
   tools/backlog task edit lens-N lens-M --add-doc doc-N
   ```

   If the first command finds one, leave it as it is and create none.

8. **Check the result**:
   - `tools/backlog task list --ready --plain` shows, of this feature, only tasks that can start now
   - Every approved task is in the list of step 1 once
   - Every requirement and every success criterion in spec.md is covered by a task. A success criterion that somebody only has to try or accept is covered by a criterion of a task to verify. Name any that is not

9. **Close the Shape task**: Tick "The plan is split into tasks", and each other criterion the spec and the plan meet. A question that is still open on it moves to the task it holds up, or is answered. Then set the task to Done with `tools/backlog task edit lens-N --check-ac <index> -s Done`. The tool refuses while a criterion is open: name that one, and leave the task as it is. The spec, the plan, the decisions, the tasks and the plan of tasks reach `main` in the pull request of this task, so commit them on its branch and push once, before anything is built on them. No task that builds is taken before it is merged. Run `/speckit-analyze` on the same branch, so that what it finds is in there too.

## Mandatory Post-Execution Hooks

**You MUST complete this section before reporting completion to the user.**

Check if `.specify/extensions.yml` exists in the project root.
- If it does not exist, or no hooks are registered under `hooks.after_tasks`, skip to the Completion Report.
- If it exists, read it and look for entries under the `hooks.after_tasks` key.
- If the YAML cannot be parsed or is invalid, do not skip silently: tell the user that `.specify/extensions.yml` could not be read (include the parser error) and that no hooks were checked, including any mandatory (`optional: false`) hooks registered there, then continue to the Completion Report.
- Filter out hooks where `enabled` is explicitly `false`. Treat hooks without an `enabled` field as enabled by default.
- For each remaining hook, do **not** attempt to interpret or evaluate hook `condition` expressions:
  - If the hook has no `condition` field, or it is null/empty, treat the hook as executable
  - If the hook defines a non-empty `condition`, skip the hook and leave condition evaluation to the HookExecutor implementation
- When constructing command invocations from hook command names, replace dots (`.`) with hyphens (`-`). For example, `speckit.git.commit` → `/speckit-git-commit`.
- For each executable hook, output the following based on its `optional` flag:
  - **Mandatory hook** (`optional: false`) — **You MUST emit `EXECUTE_COMMAND:` for each mandatory hook**:
    ```
    ## Extension Hooks

    **Automatic Hook**: {extension}
    Executing: `/{command}`
    EXECUTE_COMMAND: {command}
    ```
    After emitting the block above you MUST actually invoke the hook and wait for it to finish before continuing. Run it the same way you would run the command yourself in this agent/session (the invocation may differ from the literal `{command}` id shown above, e.g. a skills-mode agent runs it as `/skill:speckit-...` or `$speckit-...`). Emitting the block alone does not run the hook.
  - **Optional hook** (`optional: true`):
    ```
    ## Extension Hooks

    **Optional Hook**: {extension}
    Command: `/{command}`
    Description: {description}

    Prompt: {prompt}
    To execute: `/{command}`
    ```

## Completion Report

Output the ids of the created tasks, the id of the plan of tasks, and summary:
- Total task count
- Task count per user story
- Parallel opportunities identified
- Independent test criteria for each story
- Suggested MVP scope (typically just User Story 1)
- Dependency graph, parallel examples, and implementation strategy, as approved
- What comes next: `/speckit-analyze` on the same branch, then the pull request of the Shape task, and no task that builds before it is merged
- Format validation: Confirm ALL tasks follow the backlog format (ID, labels, dependencies, file paths, criteria, reference, milestone)

Context for task generation: $ARGUMENTS

The tasks should be immediately executable - each task must be specific enough that an LLM can complete it without context beyond the feature's design documents. This does not require copying those documents into task descriptions.

## Task Generation Rules

**CRITICAL**: Tasks MUST be organized by user story to enable independent implementation and testing.

**Tests are OPTIONAL**: Only generate test tasks if explicitly requested in the feature specification or if user requests TDD approach.

### Backlog Format (REQUIRED)

Every task MUST be created in this form:

```sh
tools/backlog task create "Title" -l phase-N,USn \
  -d "What to do, with the exact file path. Why, and what is not obvious" \
  --ac "something a test or a person can check" \
  --dep lens-N --ref specs/NNN-name/spec.md -m "NNN-name"
```

**Format Components**:

1. **State**: No checkbox. A new task is To Do, and its status says the rest
2. **Task ID**: The tool gives it (LENS-29, LENS-30...). Create in execution order, and never pick or reuse one
3. **Parallel**: A task is parallelizable if it touches different files and needs no incomplete task. It then has NO dependency on its neighbours. Every other order is a `--dep`, a shared file included
   - Setup phase: the first task depends on nothing
   - Foundational phase: depends on the setup tasks it needs, and blocks every user story: the first tasks of each story depend on it
   - Polish phase: depends on the stories it covers
4. **Labels**: `phase-N` for every task you create here, and the story label REQUIRED for user story phase tasks only
   - Format: `US1`, `US2`, `US3`, etc. (maps to user stories from spec.md)
   - Phase 1 is always Setup and phase 2 always Foundational, also when a feature has no task there. The label is the only place that holds the phase
   - Setup phase: NO story label
   - Foundational phase: NO story label
   - User Story phases: MUST have story label
   - Polish phase: NO story label
5. **Title**: Imperative, clear on its own on the board
6. **Description**: Clear action with exact file path
7. **Acceptance criteria**: At least one. Each can be checked by a test or by a person
8. **Reference**: `--ref` to the feature's spec.md, for whoever reads the tasks of a spec. A `--ref` to another spec is context
9. **Milestone**: `-m` with the name of the feature's directory, for every task of the feature. The later steps go by it

**Examples**:

- ✅ CORRECT: `"Create the project structure" -l phase-1 -d "Per the implementation plan: ..." --ac "..." --ref ...`
- ✅ CORRECT: `"Implement the authentication middleware" -l phase-2 -d "In src/middleware/auth.py ..." --ac "..." --dep lens-30 --ref ...`
- ✅ CORRECT: `"Create the User model" -l phase-3,US1 -d "In src/models/user.py ..." --ac "..." --dep lens-31 --ref ...`
- ✅ CORRECT: `"Implement UserService" -l phase-3,US1 -d "In src/services/user_service.py ..." --ac "..." --dep lens-32 --ref ...`
- ❌ WRONG: `"Create the User model" --ref ...` (missing phase and story label, file path, and criteria)
- ❌ WRONG: `- [ ] T001 [US1] Create model` in tasks.md (a second place for the task and its state)
- ❌ WRONG: `"Create the User model" -l phase-3,US1 -d "..." --ac "..."` (missing reference and milestone: no later step finds it)
- ❌ WRONG: `"Create the model" -l phase-3,US1 -d "Create the model" ...` (missing file path)

### Rules of This Repository

- **One pull request.** One task is one pull request that leaves Lens working. The only exception is a test that fails until another task is built: it shares that task's pull request, so `main` stays working. Give both the label `shared-pr`, make that task depend on the test, and give the test every other dependency of the two.
- **Tests.** Every task is built test first, so it brings its own tests, also when the feature has no test tasks.
- **Invariants.** A task that touches an invariant of the constitution names it by number in its criteria. The code it covers does not merge without its test, `TestInvariant<N>...`.
- **The maintainer.** What only the maintainer can do, such as a try on their phone or on real hardware, is a criterion of its own, or the criterion of a task of its own, so that it holds up nothing else. It is never a `task ask`. The task says what to try. Each fact in the spec's open questions that only a try can show becomes such a criterion.
- **Waiting.** A task that waits for something else than a task, such as a release of another tool, gets the label `waits`, and its description starts with `Waits for`. [What a status says](../next-task/SKILL.md#what-a-status-says) has the rest. It does not keep a feature from being built.

#### Name the feature

Spec Kit's scripts read the current feature from `SPECIFY_FEATURE_DIRECTORY`, or from `.specify/feature.json`, which git ignores. A new worktree does not have that file, and an old one may name another feature. So name the feature in front of every call, as its directory:

```sh
SPECIFY_FEATURE_DIRECTORY=specs/NNN-name .specify/scripts/bash/check-prerequisites.sh --json
```

Take it from what the user named. If they named none, take it from the `--ref` of the task to its spec. If the task refers to several specs, it is the one its milestone is named after. If there is still no answer, ask. Do not export the variable: `/speckit-specify`, which always starts a new directory, would take it as the one to write.

#### Milestones

A feature is a milestone, named like its directory in `specs/`, such as `002-log`. Each task that is part of the feature is in it: its "Shape ..." task, its build tasks, and what `/speckit-analyze`, `/speckit-checklist` and `/speckit-converge` add. A task without a spec has none. The milestone of `specs/001-first-version` is older than this rule and is called "First version".

- The name given with `-m` is the whole milestone, so nobody has to add it first. Do not run `tools/backlog milestone add`: it counts in its own checkout, so two branches get the same id, and after the merge the tasks of both features are in one milestone. The tool takes any name without a word, so write it exactly.
- `tools/backlog milestone list --show-completed --plain` lists it under "Completed milestones" when all its tasks are Done.
- What `/speckit-converge` finds missing goes into the milestone also when that opens a completed one again: a gap means that the feature is not complete.
- New work that only refers to the spec of a completed feature gets the `--ref`, and no milestone of that feature.

#### The tasks of one feature

A task belongs to the feature whose milestone it is in. A further `--ref` to another spec is context. List the milestone to see what is built and what is open, once as it is and once with `--completed`:

```sh
tools/backlog task list -m "NNN-name" --plain --max-count 500
```

To read everything that touches a spec, list the tasks that refer to it. `--search` does not look at references, so use this, in the same two ways:

```sh
tools/backlog task list --json | node -e 'for (const t of JSON.parse(require("fs").readFileSync(0)).tasks) if (t.references.some(r => r.includes("specs/NNN-name/"))) console.log(t.id, t.status, t.labels.join(","), t.title)'
```

Both also read other branches. `tools/backlog task view lens-N --plain` shows one task in full. A task that begins with "Shape" is not one to build.

#### The plan of tasks

What a feature's tasks have in common is one document in the backlog, named "Plan of tasks: NNN-name". It has the goal, the independent test and the checkpoint of each phase, the dependencies, the parallel examples and the implementation strategy. It names the tasks by id and never says their state. `/speckit-tasks` writes it once, and the "Shape ..." task and every task the feature has then link to it. No other step edits it: `doc edit` replaces the whole text, so two branches would undo each other's. A task added later links to it with `--doc doc-N`, and says in its own description what the document would have said: its purpose, and the checkpoint or test it is checked against.

```sh
tools/backlog doc list --search "Plan of tasks: NNN-name" --plain   # its id
tools/backlog doc view doc-N --plain
```

#### Older features

A spec from before this flow, such as 001 to 004, lacks some of its parts. The old record stands in, and nobody makes the missing parts up later:

- No milestone on a task: the later tasks of 001 only refer to its spec. The command by reference lists them.
- No plan of tasks: plan.md has the phases and their order, the stories in spec.md have the goals and independent tests, and the criteria of a phase's tasks are its checkpoint. A task added now says its own purpose and checkpoint.
- No "Shape ..." task: a spec and a plan that are on `main` were approved when they were merged. There is nothing to tick or to close.

### Task Organization

1. **From User Stories (spec.md)** - PRIMARY ORGANIZATION:
   - Each user story (P1, P2, P3...) gets its own phase
   - Map all related components to their story:
     - Models needed for that story
     - Services needed for that story
     - Interfaces/UI needed for that story
     - If tests requested: Tests specific to that story
   - Mark story dependencies (most stories should be independent)

2. **From Contracts**:
   - Map each interface contract → to the user story it serves
   - If tests requested: Each interface contract → contract test task, parallel to the others, before implementation in that story's phase

3. **From Data Model**:
   - Map each entity to the user story(ies) that need it
   - If entity serves multiple stories: Put in earliest story or Setup phase
   - Relationships → service layer tasks in appropriate story phase
   - data-model.md is the canonical source for field constraints (max/min length, nullable/required, enum values, validation rules), including constraints encoded in field types
   - Cite each constrained field explicitly using `data-model.md` and its exact `Entity.field` in the implementing task description; plain text or links are acceptable when both are unambiguous. A shared implementing task may cite multiple fields
   - Associate each cited field explicitly with its canonical definition. A field mention elsewhere in the task is not a citation merely because other fields in that task cite data-model.md
   - Use citations instead of duplicated constraint prose. Do not require verbatim copies of constraints in tasks. Do not restate unchanged constraints; state a constraint only when the task adds to or narrows the canonical rule, and identify that task-specific addition or narrowing. Task-specific constraints MUST NOT contradict the canonical field definition

4. **From Setup/Infrastructure**:
   - Shared infrastructure → Setup phase (Phase 1)
   - Foundational/blocking tasks → Foundational phase (Phase 2)
   - Story-specific setup → within that story's phase

### Phase Structure

- **Phase 1**: Setup (project initialization)
- **Phase 2**: Foundational (blocking prerequisites - MUST complete before user stories)
- **Phase 3+**: User Stories in priority order (P1, P2, P3...)
  - Within each story: Tests (if requested) → Models → Services → Endpoints → Integration
  - Each phase should be a complete, independently testable increment
- **Final Phase**: Polish & Cross-Cutting Concerns

## Done When

- [ ] The maintainer approved the list, and each approved task is in the backlog once, with its phase, dependencies, file paths, criteria, and milestone
- [ ] No tasks.md written
- [ ] The plan of tasks has the goals, independent tests, checkpoints, dependencies, parallel examples and strategy, and no state
- [ ] The Shape task is Done, and the spec, the plan, the decisions, the tasks and the plan of tasks are committed on its branch. With no open Shape task, the new tasks are pushed on the branch step 1 names
- [ ] Extension hooks dispatched or skipped according to the rules in Mandatory Post-Execution Hooks above
- [ ] Completion reported to user with task count, story breakdown, and MVP scope
