# Prototype: the look of Lens with a styling library

Throwaway code that answers one question. It is never merged.

**Question.** How does Lens look and feel if it is drawn with Lip Gloss and Bubble Tea, free to evolve its look, with
animation?

**Answer.** Much better, and this is the direction. What was settled by eye:

- A card is an outline with no fill. A fill means the thing can be tapped.
- Warm means something waits on the user: the header, the count, the "answer" chips and Home in the bar.
- Every card that needs the user names its action at its bottom right.
- State is a sign and a word, never colour alone.
- The row of buttons is a tab bar: a thin rule, and a thick piece of it over what is lit.
- Quit is a small chip in the header, and it asks in a dialog over a darkened screen.
- Pull requests and worktrees stand side by side in a wide pane, and worktrees become one list in a narrow one.

**What it does not answer.** How it holds on a phone, with real data, and over minutes of use. The styling trial on
`main` answers those.

## Run it

```sh
cd prototype/look
go run .
```

The data is invented. Nothing is read from the machine and nothing is typed anywhere. `go run . dump 100x40` prints
one frame as text.

## The update, as it would look

Home shows one quiet row when a newer release is there. A tap asks first, then shows each step: download, checksum,
signature, replace, restart. A wrong signature changes nothing and says so. Press `u` to bring the notice back, and
`U` to bring it back so that the next update is refused.
