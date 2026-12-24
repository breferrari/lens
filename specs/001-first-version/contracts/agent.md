# Contract: an agent

What `core` asks of a kind of agent. Claude Code is the first. An agent never talks to a terminal: it gets what a terminal saw.

| Call | Gives |
|---|---|
| `Sessions` | every running session, with its process, folder, name, the state its own file gives, and last message |
| `Prompt(session, seen)` | a prompt with answers and its `part`, or the reason it cannot be answered |
| `Box(session, seen)` | the message box and its `part`: empty, a draft, or cannot tell |

## Rules

1. `Prompt` offers answers only when all rules in [the question report](../../../docs/reading-a-question.md) hold.
2. It never crashes, hangs or lets a control code through, whatever the screen holds.
3. What it does not know is a reason, never a guess.
4. For each capture in `internal/world/testdata` it gives what `index.json` says.
5. Its `part` holds everything it used to decide, and nothing that belongs to the user's own setup, such as a status line.
6. It marks every answer to a permission prompt other than yes and no as lasting, with its whole rule.
7. Another record may stand beside the one that asks, because a session goes on working while its subagent asks. `Prompt` needs exactly one that asks, and that one has to be the same before and after.
8. A prompt is refused when it differs from the captures in anything `Prompt` uses to understand it: its lines, its title, its question, its keys, or how its answers are written.
9. A lasting answer whose whole rule is not known is not offered. It stays visible in `ByHand`, with the free text rows. `Blank` is the one of those that Lens can type into. A refused prompt has it too, if the cursor is in that empty row already. If it has the shape of an answer from another kind of prompt, the whole prompt is refused, because two may be drawn over each other.
10. A folder that the pane broke over two lines keeps the line break in the rule: whether there was a space cannot be seen.
