// Package rex is the only place that talks to the Rex terminal, so another terminal can be added beside it.
package rex

import (
	"bytes"
	"cmp"
	"context"
	_ "embed" // the scripts
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
)

var (
	//go:embed panes.lua
	panesScript string
	//go:embed pane.lua
	shared string
	//go:embed look.lua
	look string
	//go:embed send.lua
	send string
	//go:embed focus.lua
	focusScript string
	//go:embed device.lua
	deviceScript string
	//go:embed text.lua
	textScript string

	lookScript, sendScript = withShared(look), withShared(send)
)

// withShared puts what two scripts share below the first line of one, which says which script it is.
func withShared(script string) string {
	name, rest, _ := strings.Cut(script, "\n")
	return name + "\n" + shared + rest
}

// Terminal is Rex, through its command.
type Terminal struct {
	Command string        // "" means rex, wherever the PATH has it
	Env     []string      // nil means the environment of Lens
	Limit   time.Duration // for each command; 0 means 10 seconds
	Dry     string        // a file that gets what would have been typed, instead of the pane; "" means type
	Log     *record.Log   // gets a line for each command
}

// Abilities is what this version of Lens uses of Rex. Each task that brings more of the contract adds its own.
func (Terminal) Abilities() core.Abilities {
	return core.Abilities{core.Status: "", core.Send: "", core.Focus: "", core.Zoom: "", core.Follow: ""}
}

type pane struct {
	Session, Label, Window string
	ID, Failed             string
	Zoomed                 bool
	Process                struct {
		Child, Foreground process
		Ancestors         []process
	}
	Records []reported
}

type reported struct {
	ID, State, Kind, Msg string
	UpdatedAt            string `json:"updated_at"`
	Owner                process
}

func records(from []reported) (out []core.Record) {
	for _, r := range from {
		out = append(out, core.Record{ID: r.UpdatedAt, Part: core.Clean(r.ID), State: states[r.State], Kind: r.Kind, Msg: core.Clean(r.Msg), PID: r.Owner.PID})
	}
	return out
}

const asking = "blocked" // the only word of Rex that a script needs too

// states is what a program can report to Rex, in the words of Lens. Any other word stays unknown.
var states = map[string]core.State{asking: core.Asking, "working": core.Working, "idle": core.AtRest, "done": core.AtRest}

// calm is every word for a session that asks nothing.
var calm = []string{"working", "idle", "done"}

type process struct {
	PID int
	CWD string
}

func paneID(session, block string) core.PaneID { return core.PaneID(session + "/" + block) }

// Panes is every pane of every Rex session.
func (t Terminal) Panes(ctx context.Context) ([]core.Pane, error) {
	var got struct{ Panes []pane }
	if err := t.script(ctx, "panes", panesScript, struct{}{}, &got); err != nil {
		return nil, fmt.Errorf("list the panes: %w", err)
	}
	var out []core.Pane
	for _, p := range got.Panes {
		q := core.Pane{ID: paneID(p.Session, p.ID), Inside: p.ID, Folder: p.Process.Foreground.CWD, Group: p.Session, Label: p.Label, Window: p.Window, Zoomed: p.Zoomed}
		for _, x := range append([]process{p.Process.Child, p.Process.Foreground}, p.Process.Ancestors...) {
			if x.PID > 0 {
				q.PIDs = append(q.PIDs, x.PID)
			}
		}
		if p.Failed != "" {
			q.Err = fmt.Errorf("read the status of a pane: %s", core.Clean(p.Failed))
		}
		q.Records = records(p.Records)
		out = append(out, q)
	}
	return out, nil
}

// target is what a script needs to find a pane.
type target struct {
	Session string `json:"session"`
	Block   string `json:"block"`
}

func find(id core.PaneID) (target, error) {
	session, block, ok := strings.Cut(string(id), "/")
	if !ok || session == "" || block == "" { // without a name rex would take the pane that has the focus
		return target{}, fmt.Errorf("%q is not a pane of rex", id)
	}
	return target{session, block}, nil
}

// Look reads what is visible in a pane now, and its records before and after that.
func (t Terminal) Look(ctx context.Context, id core.PaneID, above int) (core.Seen, error) {
	at, err := find(id)
	if err != nil {
		return core.Seen{}, err
	}
	var got struct {
		Before, After []reported
		Lines         []string
		Cursor        core.Cell
		Above         int
	}
	args := struct {
		target
		Above int `json:"above"`
	}{at, above}
	if err := t.script(ctx, "look", lookScript, args, &got); err != nil {
		return core.Seen{}, fmt.Errorf("look at a pane: %w", err)
	}
	if len(got.Lines) == 0 {
		return core.Seen{}, errors.New("look at a pane: rex gave no lines")
	}
	s := core.Seen{Pane: id, Before: records(got.Before), After: records(got.After), Cursor: got.Cursor, Above: got.Above}
	for _, l := range got.Lines {
		s.Lines = append(s.Lines, core.Line{Text: text(l), Raw: l})
	}
	return s, nil
}

// Read gives the last lines of panes, in their order.
func (t Terminal) Read(ctx context.Context, ids []core.PaneID) ([]core.Text, error) {
	args := struct {
		Panes []target `json:"panes"`
		Lines int      `json:"lines"`
	}{Lines: core.LinesRead}
	out := make([]core.Text, len(ids))
	var asked []int
	for i, id := range ids {
		at, err := find(id)
		if err != nil {
			out[i].Err = err
			continue
		}
		args.Panes, asked = append(args.Panes, at), append(asked, i)
	}
	if len(asked) == 0 {
		return out, ctx.Err()
	}
	var got texts
	if err := t.script(ctx, "text", textScript, args, &got); err != nil {
		return nil, err // what it is about stands beside it, and there is little room
	}
	if len(got.Texts) != len(asked) {
		return nil, errors.New("rex left some out")
	}
	for i, x := range got.Texts {
		at := &out[asked[i]]
		switch {
		case strings.Contains(x.Failed, "not_found"):
			at.Err = core.ErrGone
		case x.Failed != "":
			at.Err = errors.New(core.Clean(x.Failed))
		default:
			at.Text = core.Readable(x.Text)
		}
	}
	return out, nil
}

var skip = regexp.MustCompile(`\x1b\[(\d*)C`)

// text is a line without its codes. Rex skips cells that a program left empty instead of writing spaces.
func text(raw string) string {
	return core.Clean(skip.ReplaceAllStringFunc(raw, func(s string) string {
		n, err := strconv.Atoi(skip.FindStringSubmatch(s)[1])
		if err != nil {
			n = 1 // without a number it is one
		}
		return strings.Repeat(" ", min(n, 1000)) // no pane is wider
	}))
}

type cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// SendIf checks and types inside one script, so that nothing but the key comes after the check.
// With Dry, everything is checked the same way, but the file gets the input, and the outcome is errDry.
func (t Terminal) SendIf(ctx context.Context, id core.PaneID, seen core.Seen, part core.Part, in core.Input) (core.Outcome, error) {
	out, by, err := t.sendIf(ctx, id, seen, part, in)
	what := []record.Fact{record.Text("text", in.Text)}
	if in.At > 0 {
		what = append([]record.Fact{record.Count("at", in.At), record.ID("sign", in.Ask)}, what...)
		if n, err := strconv.Atoi(in.Text); err == nil && len(in.Text) == 1 && !in.Enter {
			what[2] = record.Count("key", n)
		}
	}
	switch in.Press {
	case core.Left:
		what[len(what)-1] = record.Is("press", "left")
	case core.Right:
		what[len(what)-1] = record.Is("press", "right")
	}
	if in.At > 0 && in.Enter && in.Text == "" && in.Shows == "" {
		what[len(what)-1] = record.Is("press", "enter")
	}
	t.Log.Add("typed", append(what, record.Yes("enter", in.Enter), record.Yes("working", in.Working),
		record.Yes("dry", t.Dry != ""), record.Is("outcome", outcomes[out]), record.Is("stopped-by", cmp.Or(by, "nothing")))...)
	return out, err
}

var outcomes = map[core.Outcome]record.Word{core.Sent: "sent", core.Changed: "nothing typed", core.Failed: "nothing typed", core.Unclear: "not certain"}

// stops are the checks of send.lua, by the name that it gives them.
var stops = map[string]record.Word{"screen": "the screen changed", "record": "the question changed", "box": "the box has more in it", "terminal": "the terminal"}

func (t Terminal) sendIf(ctx context.Context, id core.PaneID, seen core.Seen, part core.Part, in core.Input) (out core.Outcome, by record.Word, err error) {
	args := struct {
		target
		ID     string   `json:"id"`
		Asking string   `json:"asking"`
		Part   []string `json:"part"`
		Text   string   `json:"text"`
		Press  string   `json:"press,omitempty"`
		Enter  bool     `json:"enter"`
		Dry    bool     `json:"dry"`
		Page   bool     `json:"page"` // of a dialog: the record is the same for all of them, so the screen has the last word
		Shows  string   `json:"shows,omitempty"`
		Cursor cell     `json:"cursor"` // its row in the part
		Above  int      `json:"above"`
		Calm   []string `json:"calm,omitempty"` // the states in which a message may go to a session that works
		PID    int      `json:"pid"`
	}{Asking: asking, Above: seen.Above, Text: in.Text, Press: string(in.Press), Enter: in.Enter, Dry: t.Dry != "", Page: in.At > 0}

	r, held := seen.Record()
	if in.Working {
		if r, held = seen.Quiet(); held {
			args.Calm, args.PID = calm, r.PID
		}
	}
	lines, whole := part.Of(seen)
	at, err := find(id)
	switch {
	case err != nil:
	case ctx.Err() != nil:
		err = ctx.Err()
	case seen.Pane != id:
		err = errors.New("this was seen in another pane")
	case !held:
		err = errors.New("it is not certain what was open when Lens looked")
	case !whole:
		err = errors.New("the lines to compare are not all there")
	case in.Text == "" && !in.Enter && in.Press == "":
		err = errors.New("there is nothing to type")
	case in.Press != "" && (in.Text != "" || in.Enter || in.Press != core.Left && in.Press != core.Right):
		err = errors.New("only left and right can be pressed, and alone")
	case strings.Contains(in.Text, "\n") || core.Clean(in.Text) != in.Text:
		err = errors.New("the text has a line end or a control code in it") // which could press a key nobody asked for
	}
	if err == nil && in.Shows != "" && seen.Cursor == (core.Cell{}) {
		err = errors.New("it is not known where the cursor was")
	}
	if err != nil {
		return core.Failed, "Lens, before it asked the terminal", fmt.Errorf("nothing was typed: %w", err)
	}
	args.Shows = strings.Join(strings.Fields(in.Shows), "")
	args.Cursor = cell{seen.Cursor.Row - part.From, seen.Cursor.Col}
	args.target, args.ID = at, r.ID
	for _, l := range lines {
		args.Part = append(args.Part, l.Raw)
	}

	var got sent
	if err := t.script(ctx, "send", sendScript, args, &got); err != nil {
		return core.Unclear, "the terminal", fmt.Errorf("not sure whether it arrived: %w", err)
	}
	by = stops[got.By]
	switch got.Outcome {
	case "sent":
		if err := t.note(in); err != nil {
			return core.Failed, by, fmt.Errorf("nothing was typed: %w", err)
		}
		if t.Dry != "" {
			return core.Failed, by, errDry
		}
		return core.Sent, by, nil
	case "changed":
		return core.Changed, by, nil
	case "failed":
		return core.Failed, by, fmt.Errorf("nothing was typed: %s", core.Clean(got.Why))
	}
	if why := core.Clean(got.Why); strings.HasPrefix(why, "typed, ") {
		return core.Unclear, by, errors.New(why) // that much is sure
	}
	return core.Unclear, by, fmt.Errorf("not sure whether it arrived: %s", core.Clean(got.Why))
}

// errDry says so each time, because whoever uses Lens may not know how it was started.
var errDry = errors.New("nothing was typed: typing is off (LENS_DRY)")

// note writes what would have been typed, in the words of the rex command.
func (t Terminal) note(in core.Input) (err error) {
	if t.Dry == "" {
		return nil
	}
	f, err := os.OpenFile(t.Dry, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	var said string
	if in.Text != "" {
		said = "send " + in.Text + "\n"
	}
	if in.Press != "" {
		said = "send-key " + string(in.Press) + "\n"
	}
	if in.Enter {
		said += "send-key enter\n"
	}
	_, err = f.WriteString(said)
	return err
}

// Zoom fills the window with a pane, or restores its layout. Without --on or --off rex would switch between the two, and
// that would be the wrong way when it changed just before.
func (t Terminal) Zoom(ctx context.Context, id core.PaneID, on bool) error {
	at, err := find(id)
	if err != nil {
		return err
	}
	to := "--off"
	if on {
		to = "--on"
	}
	began := time.Now()
	_, err = t.run(ctx, nil, "zoom", "-s", at.Session, "-b", at.Block, to)
	result, why := record.Word("ok"), ""
	if err != nil {
		result, why = "failed", err.Error()
	}
	t.called(record.Is("command", "zoom"), time.Since(began), result, why)
	return err
}

// shown is what focus.lua says: why the pane is not on the screen, or "".
type shown struct{ Why string }

func (s *shown) said() (record.Word, string) {
	if s.Why != "" {
		return "not shown", s.Why
	}
	return "ok", ""
}

// Device is the app that shows a pane, or the zero one if none does.
func (t Terminal) Device(ctx context.Context, id core.PaneID) (d core.Device, err error) {
	at, err := find(id)
	if err != nil {
		return d, err
	}
	return d, t.script(ctx, "device", deviceScript, at, &d)
}

// texts is what text.lua says. A pane that is gone is no failure.
type texts struct {
	Texts []struct{ Text, Failed string }
}

func (s *texts) said() (record.Word, string) {
	for _, x := range s.Texts {
		if x.Failed != "" && !strings.Contains(x.Failed, "not_found") {
			return "not all", x.Failed
		}
	}
	return "ok", ""
}

// sent is what send.lua says: what became of it, why it is not known, and which check stopped it.
type sent struct{ Outcome, Why, By string }

func (s *sent) said() (record.Word, string) {
	if s.Why != "" {
		return "stopped", s.Why
	}
	return "ok", ""
}

// Focus goes to a pane, also in another tab or session, and shows it in the app that shows Lens. If only the second did
// not work, the pane has the focus all the same.
func (t Terminal) Focus(ctx context.Context, from, to core.PaneID) error {
	at, err := find(to)
	if err != nil {
		return err
	}
	own, _ := find(from) // without it, no app is known to ask
	var got shown
	if err := t.script(ctx, "focus", focusScript, map[string]target{"from": own, "to": at}, &got); err != nil {
		return err
	}
	switch why := got.Why; {
	case why == "":
		return nil
	case why == "nobody":
		return errors.New("no Rex app shows Lens")
	case strings.Contains(why, "refused"):
		// It is off at first, on a phone too. Without it nothing makes an app show another tab.
		return errors.New("the Rex app on this device did not let Lens change the tab. Turn on Remote Control in its settings, under General, then tap again")
	case why == "front":
		return errors.New("it is in front already, says Rex")
	case why == "behind":
		return errors.New("the pane did not come to the front")
	case strings.Contains(why, "timeout"), strings.Contains(why, "client_unavailable"):
		return errors.New("the Rex app did not answer")
	default:
		return errors.New(core.Clean(why))
	}
}

func (t Terminal) called(what record.Fact, took time.Duration, result record.Word, why string) {
	facts := []record.Fact{what, record.Count("ms", int(took.Milliseconds())), record.Is("result", result)}
	if why != "" {
		facts = append(facts, record.Said("why", why))
	}
	t.Log.Add("rex", facts...)
}

// script runs one of the scripts inside Rex. What it needs goes through the input, never the command line,
// where every other program could read it.
func (t Terminal) script(ctx context.Context, name record.Word, lua string, args, into any) (err error) {
	began := time.Now()
	defer func() {
		took := time.Since(began)
		if (name == "panes" || name == "device") && err == nil && took < time.Second { // it runs all the time, and what it found has lines of its own
			return
		}
		result, why := record.Word("ok"), ""
		if err != nil {
			result, why = "failed", err.Error()
		} else if x, ok := into.(interface{ said() (record.Word, string) }); ok {
			result, why = x.said()
		}
		t.called(record.Is("script", name), took, result, why)
	}()

	in, err := json.Marshal(args)
	if err != nil {
		return err
	}
	o, err := t.run(ctx, in, "do", "-e", lua, "--args", "-")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(o, into); err != nil {
		return fmt.Errorf("read what rex answered: %w", err)
	}
	return nil
}

func (t Terminal) run(ctx context.Context, in []byte, args ...string) ([]byte, error) {
	limit, command := t.Limit, t.Command
	if limit == 0 {
		limit = 10 * time.Second
	}
	if command == "" {
		command = "rex"
	}
	ctx, stop := context.WithTimeout(ctx, limit)
	defer stop()
	c := exec.CommandContext(ctx, command, args...)
	c.Env, c.Stdin = t.Env, bytes.NewReader(in)
	c.WaitDelay = time.Second // a child that keeps the output open must not hold Lens up
	o, err := c.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("rex did not answer in time: %w", ctx.Err())
	}
	if e, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, fmt.Errorf("rex: %s: %w", core.Clean(strings.TrimSpace(string(e.Stderr))), err)
	}
	return o, err
}

// Here is what Rex calls the pane that this program was started in, or empty if that is not in Rex. It is the Inside of
// that pane.
func Here() string { return os.Getenv("REX_BLOCK") }

// About says which terminal this program was started in, for the log.
func About() []record.Fact {
	name := record.Word("another")
	if os.Getenv("TERM_PROGRAM") == "rex" {
		name = "Rex"
	}
	return []record.Fact{record.Is("terminal", name), record.Version("terminal-version", os.Getenv("TERM_PROGRAM_VERSION"))}
}
