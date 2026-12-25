# Contract: commands, keys and settings

What it does for the user is in the [spec](../spec.md). This is the exact form.

## Commands

| Command | Does | Exit code |
|---|---|---|
| `lens` | runs in this pane. If one is already running in a pane, it says where, and Enter goes there. One that is in no pane any more ends, and this one takes its place | 0, also after going there; 1 if one is running |
| `lens show PATH [--title TEXT]` | opens a file, picture or folder | 0; 1 if Lens is not running; 2 if used wrongly |
| `lens ask QUESTION OPTION OPTION...` | asks. At least two options, each a text or a picture. The name of a picture that is not there counts as a text | the same |
| `lens reload` | restarts Lens with the installed version. Whether that worked is said in the pane | the same |
| `lens version` | prints the version. Used by reload to try the new program | 0; 2 if used wrongly |

`show`, `ask` and `reload` return when Lens has taken the request, not when it is answered. The answer to `ask` is typed into the asking session as `2. the option's text`.

## The socket

One request for each connection, as one line of JSON, at most 1 MB. One line comes back: `{"ok":true}` or `{"error":"..."}`. A request names the pane it came from, as the terminal calls it inside that pane. Lens finds the session in that pane by itself and does not trust a name in the request.

A second `lens` asks with `{"start":true}`. The one that is running ends after `{"ok":true}` if the terminal has its pane no more. Otherwise the error comes with `pane` and `label`: the pane that it is in, and the name of the session of the terminal around it. Both are left out if they are not known.

At a restart the old version gives the new one the lock of the socket, as an open file with its number in `LENS_LOCK`. That is not a setting: a number that is not this lock is ignored.

## Keys

| Key | Does |
|---|---|
| `h`, `p`, `q`, Ctrl-C | Home, Follow, quit, quit |
| ← Backspace, → | Back, Next |
| ↑ ↓ `k` `j`, Page Up, Page Down, Space | scroll |
| `1` to `9` | choose an answer, or open an entry |
| `w` | write to the open session, or your own answer to its question |
| Enter | confirm what is chosen |

While the field is open, each letter and digit goes into it. ← → move the cursor, ↑ ↓ Page Up Page Down scroll what the session said, Enter sends, and Ctrl-C closes the field. Pasted text goes into the field as one line. Anywhere else it does nothing.

## Settings

`LENS_CODE`, `LENS_NOTES`, `LENS_QMD_INDEX`, `LENS_PICTURES`, `LENS_SOCK`, `LENS_WATCH` and `LENS_DRY`, as in the spec. With `LENS_DRY`, every check still runs, and the file gets what would have been typed. Lens then says that nothing was typed, and why.
