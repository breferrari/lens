# Contract: an agent

What `core` asks of a kind of agent. Claude Code is the first. An agent never talks to a terminal: it gets what a terminal saw.

| Call | Gives |
|---|---|
| `Sessions` | every running session, with its process, folder, name, the state its own file gives, and last message |
| `Prompt(session, seen)` | a prompt with answers and its `part`, or the reason it cannot be answered |
| `Box(seen)` | the message box and its `part`: empty, a draft, or cannot tell |

## Rules

1. `Prompt` offers answers only when all rules in [the question report](../../../docs/reading-a-question.md) hold.
2. It never crashes, hangs or lets a control code through, whatever the screen holds.
3. What it does not know is a reason, never a guess.
4. For each capture in `internal/world/testdata` it gives what `index.json` says.
5. Its `part` holds everything it used to decide, and nothing that belongs to the user's own setup, such as a status line.
6. It marks every answer to a permission prompt other than yes and no as lasting, with its whole rule.
