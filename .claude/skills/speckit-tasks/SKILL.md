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

1. **Setup**: Run `.specify/scripts/bash/setup-tasks.sh --json` from repo root and parse FEATURE_DIR, TASKS_TEMPLATE_CONTENT, TASKS_TEMPLATE, and AVAILABLE_DOCS list. `FEATURE_DIR` and `TASKS_TEMPLATE` must be absolute paths when provided. `AVAILABLE_DOCS` is a list of document names/relative paths available under `FEATURE_DIR` (for example `research.md` or `contracts/`). For single quotes in args like "I'm Groot", use escape syntax: e.g 'I'\''m Groot' (or double-quote if possible: "I'm Groot").
   - If it finds no feature directory, as in a new worktree, put `SPECIFY_FEATURE_DIRECTORY=specs/NNN-name` before the command.
   - **Approval**: The maintainer has approved plan.md, and its constitution check passes. If not, stop and ask. Then tick "The maintainer approved the plan" on the feature's "Shape ..." task, with `tools/backlog task edit lens-N --check-ac <index>`: [next-task](../next-task/SKILL.md#the-shape-task) says what that task is. The decisions that research.md links are then accepted too: `tools/backlog decision accept decision-N` for each that is still proposed, and `tools/backlog decision reject decision-N` for one the maintainer turned down.
   - **Tasks that exist**: Look for every task that refers to the spec, also those outside its milestone. `--search` does not look at references, so list them with this, once as it is and once with `--completed`:

     ```sh
     tools/backlog task list --json | node -e 'for (const t of JSON.parse(require("fs").readFileSync(0)).tasks) if (t.references.some(r => r.includes("specs/NNN-name/"))) console.log(t.id, t.status, t.labels.join(","), t.title)'
     ```

     Add what is missing, never a second copy. What exists goes into the draft too, with its id. Then read `tools/backlog draft list --plain`: drafts are work waiting for its moment. If this plan brings that moment, promote the draft in step 6 with `tools/backlog draft promote`. Make it wait on the right task and refer to the spec, with `tools/backlog task edit lens-N --add-dep lens-M --add-ref specs/NNN-name/spec.md -m "Name"`.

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

4. **Draft the tasks**: The draft is what you show in step 5. There is no tasks.md: what is approved becomes tasks in step 6 and the build document in step 7. Use TASKS_TEMPLATE_CONTENT (from the JSON output above) as the structure. For compatibility with older setup scripts that omit TASKS_TEMPLATE_CONTENT, read TASKS_TEMPLATE instead. Fill with:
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

5. **Show the draft and wait**: Show the maintainer every task (title, phase, story, file paths, criteria, what waits on what), the dependencies section, the parallel examples, and the implementation strategy. Wait for their yes. No answer is not a yes. Until then, write nothing.

6. **Create the tasks**: Create what they approved with `tools/backlog task create`, in execution order, so that each `--dep` can name an id the tool has already given.

7. **Write the build document**: What the tasks do not hold goes into one backlog document for the feature, "How to build Name", with the name of its milestone. Its structure is that of the template: each phase with its purpose or goal, its independent test, its checkpoint and the ids of its tasks, then the dependencies, the parallel examples and the implementation strategy, as approved. It takes in the feature's tasks that existed already. The first line links the spec, as `../../specs/NNN-name/spec.md`. It holds no state: no checkbox and no status, and no title or detail that is on a task. Write the text to a file outside the repository, then:

   ```sh
   tools/backlog doc list --search "How to build Name" --plain
   tools/backlog doc create "How to build Name" --content "$(cat <file>)"
   tools/backlog task edit lens-N --add-doc doc-N
   ```

   The last one links it from the "Shape ..." task. The document is written once. If the first command finds it, leave it as it is, and so does every later step: two agents that each edit it would undo each other's text. A task added after it says in its own description what it is for and how to tell that it is finished, and links the document with `--doc doc-N`.

8. **Check the result**:
   - `tools/backlog task list --ready --plain` shows, of this feature, only tasks that can start now
   - Every approved task is in the list of step 1 once
   - Every requirement in spec.md is covered by a task. Name any that is not

9. **Close the Shape task**: Tick "The plan is split into tasks", and set it to Done with `tools/backlog task edit lens-N --check-ac <index> -s Done`. The tool refuses while a criterion is open: name that one, and leave the task as it is. The spec, the plan, the decisions, the tasks and the build document reach `main` in the pull request of this task. No task that builds is taken before it is merged, because a worktree from `origin/main` does not hold a task that is only on another branch, and the tool refuses to change it there.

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

Output the ids of the created tasks, the id of the build document, and summary:
- Total task count
- Task count per user story
- Parallel opportunities identified
- Independent test criteria for each story
- Suggested MVP scope (typically just User Story 1)
- Dependency graph, parallel examples, and implementation strategy, as approved
- What comes next: `/speckit-analyze`, then the pull request of the Shape task, and no task that builds before it is merged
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
  --dep lens-N --ref specs/NNN-name/spec.md -m "Name"
```

**Format Components**:

1. **State**: No checkbox. A new task is To Do, and its status says the rest
2. **Task ID**: The tool gives it (LENS-29, LENS-30...). Create in execution order, and never pick or reuse one
3. **Parallel**: A task is parallelizable if it touches different files and needs no incomplete task. It then has NO dependency on its neighbours. Every other order is a `--dep`, a shared file included
   - Setup phase: the first task depends on nothing
   - Foundational phase: depends on the setup tasks it needs, and blocks every user story: the first tasks of each story depend on it
   - Polish phase: depends on the stories it covers
4. **Labels**: `phase-N` for every task, and the story label REQUIRED for user story phase tasks only
   - Format: `US1`, `US2`, `US3`, etc. (maps to user stories from spec.md)
   - Phase 1 is always Setup and phase 2 always Foundational, also when a feature has no task there. The label is the only place that holds the phase
   - Setup phase: NO story label
   - Foundational phase: NO story label
   - User Story phases: MUST have story label
   - Polish phase: NO story label
5. **Title**: Imperative, clear on its own on the board
6. **Description**: Clear action with exact file path
7. **Acceptance criteria**: At least one. Each can be checked by a test or by a person
8. **Reference**: `--ref` to the feature's spec.md. Every later step finds the tasks through it
9. **Milestone**: `-m` with the feature's milestone, for every task of the feature

**Examples**:

- ✅ CORRECT: `"Create the project structure" -l phase-1 -d "Per the implementation plan: ..." --ac "..." --ref ...`
- ✅ CORRECT: `"Implement the authentication middleware" -l phase-2 -d "In src/middleware/auth.py ..." --ac "..." --dep lens-30 --ref ...`
- ✅ CORRECT: `"Create the User model" -l phase-3,US1 -d "In src/models/user.py ..." --ac "..." --dep lens-31 --ref ...`
- ✅ CORRECT: `"Implement UserService" -l phase-3,US1 -d "In src/services/user_service.py ..." --ac "..." --dep lens-32 --ref ...`
- ❌ WRONG: `"Create the User model" --ref ...` (missing phase and story label, file path, and criteria)
- ❌ WRONG: `- [ ] T001 [US1] Create model` in tasks.md (a second place for the task and its state)
- ❌ WRONG: `"Create the User model" -l phase-3,US1 -d "..." --ac "..."` (missing reference: no later step finds it)
- ❌ WRONG: `"Create the model" -l phase-3,US1 -d "Create the model" ...` (missing file path)

### Rules of This Repository

- **One pull request.** Each task is one pull request that leaves Lens working. A test task that fails until another task is built goes into one pull request with that task: give both the label `shared-pr`, make the other one wait for the test task, and give the test task every other dependency of the two.
- **Milestone.** A feature is a milestone, named after its folder in plain words: `specs/001-first-version` is "First version". The name given with `-m` is the whole milestone: do not run `tools/backlog milestone add`. The file it makes has a number, two branches can give the same number to two features, and after the merge the tasks of one are listed under the other. The tool takes any name without a word, so write it exactly as the feature's other tasks have it. A task belongs to the feature whose milestone it is in. A further reference to another spec is context. A task without a spec has no milestone.
  - **Completed.** `tools/backlog milestone list --show-completed --plain` lists it under "Completed milestones", which means that all its tasks are Done. What `/speckit-converge` found missing from what the spec promised goes into the milestone, also when that reopens it: a gap means that the feature is not complete. Anything else stays out: new work that only refers to the spec of a completed feature keeps the reference and gets no `-m`.
- **Tests.** Every task is built test first, so it brings its own tests, also when the feature has no test tasks.
- **Invariants.** A task that touches an invariant of the constitution names it by number in its criteria. The code it covers does not merge without its test, `TestInvariant<N>...`.
- **The maintainer.** What only the maintainer can do, such as a try on their phone or on real hardware, is a criterion of its own, or the criterion of a task of its own, so that it holds up nothing else. It is never a `task ask`.
- **Waiting.** A task that waits for something nobody has yet, such as a release of another tool, gets the label `waits`, and its description says for what. `/next-task` passes it over, and it does not keep a feature from being built.
- **Older features.** A spec from before this flow, such as 001 to 004, lacks some of its parts. The old record stands in, and nobody makes the missing parts up later:
  - No milestone: its tasks are the ones that refer to the spec. The command in step 1 lists them.
  - No build document: plan.md has the phases and their order, the stories in spec.md have the goals and independent tests, and the criteria of a phase's tasks are its checkpoint. When this command splits a new plan for such a spec, it writes the document, with the tasks that exist, and links it from the new tasks.
  - No "Shape ..." task: a spec and a plan that are on `main` were approved when they were merged. There is nothing to tick or to close, and new tasks go [with the work at hand](../next-task/SKILL.md#a-task-for-later).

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
- [ ] The build document has the goals, independent tests, checkpoints, dependencies, parallel examples and strategy, and no state
- [ ] The Shape task, if the feature has one, is Done, and its pull request holds the spec, the plan, the decisions, the tasks and the build document
- [ ] Extension hooks dispatched or skipped according to the rules in Mandatory Post-Execution Hooks above
- [ ] Completion reported to user with task count, story breakdown, and MVP scope
