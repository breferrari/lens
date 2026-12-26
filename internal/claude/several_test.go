package claude

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
)

// dialogs is the captures of dialogs that ask several questions, with what each should lead to.
type dialogs map[string]struct {
	What, Key string
	Want      struct {
		At                           int
		Answered                     []int
		Offer, Review, Notes, Ticked []string
		Given, Refuse, Ended         string
	}
	seen core.Seen
}

func several(t testing.TB) dialogs {
	t.Helper()
	read := func(name string, to any) {
		b, err := os.ReadFile(filepath.Join(captures, "several-questions", name+".json"))
		if err == nil {
			err = json.Unmarshal(b, to)
		}
		if err != nil {
			t.Fatal(name, err)
		}
	}
	all := dialogs{}
	read("index", &all)
	files, err := filepath.Glob(filepath.Join(captures, "several-questions", "*.json"))
	if err != nil || len(files) != len(all)+1 || len(all) < 20 {
		t.Fatalf("%d captures in the index and %d files, %v", len(all), len(files), err)
	}
	for name, c := range all {
		read(name, &c.seen)
		all[name] = c
	}
	return all
}

func (d dialogs) read(name string) core.Prompt { return pageOf(d[name].seen) }

func pageOf(seen core.Seen) core.Prompt {
	return Agent{}.Prompt(core.Session{PID: seen.Before[0].PID, State: core.Asking}, seen)
}

func init() {
	why["a question has no answer"] = notAll
	why["the cursor is on Next"] = onNext
	why["which question is open is not known"] = whichOpen
	why["an answer has a note"] = aNote
}

func TestEachPageOfADialogWithSeveralQuestions(t *testing.T) {
	t.Parallel()
	all := several(t)
	for name, c := range all {
		p, want := all.read(name), c.Want
		if p.Refusal != why[want.Refuse] || want.Refuse != "" && why[want.Refuse] == "" {
			t.Errorf("%s: refused with %q, want %q", name, p.Refusal, want.Refuse)
			continue
		}
		var answered []int
		for i, s := range p.Steps {
			if s.Answered {
				answered = append(answered, i+1)
			}
		}
		var given, ticked []string
		for _, a := range p.Answers {
			if a.Given && p.Many {
				ticked = append(ticked, a.Text)
			} else if a.Given {
				given = append(given, a.Text)
			}
		}
		if p.Own != "" {
			given = append(given, p.Own)
		}
		if p.At != want.At || !slices.Equal(answered, want.Answered) || !slices.Equal(offered(p), want.Offer) || strings.Join(given, "+") != want.Given ||
			!slices.Equal(ticked, want.Ticked) || !slices.Equal(p.Review, want.Review) {
			t.Errorf("%s: got page %d with %v answered, %q, given %q, ticked %q, review %q\nwant %+v", name, p.At, answered, offered(p), given, ticked, p.Review, want)
		}
		if notes := want.Notes; !slices.Equal(p.Notes, notes) && (notes != nil || strings.Join(p.Notes, "") != "") {
			t.Errorf("%s: the notes are %q, want %q", name, p.Notes, notes)
		}
		if p.Many != (p.Refusal == "" && (strings.HasPrefix(name, "many") || strings.HasPrefix(name, "alone")) && p.At == 1) {
			t.Errorf("%s: takes several answers: %v", name, p.Many)
		}
		free := p.Refusal == onFreeText || p.Refusal == typed || p.Refusal == onNext // there an arrow moves in the text
		if name == "alone-submit" {                                                  // what left does there was not captured
			if _, ok := p.Part.Of(p.Seen); p.Moves || !ok {
				t.Errorf("%s: it can go on: %v, and the part is %v", name, p.Moves, p.Part)
			}
			continue
		}
		if part, ok := p.Part.Of(p.Seen); p.Moves != (p.At > 0 && !free) || ok != p.Moves || ok && (!strings.HasPrefix(part[0].Text, "────") || !strings.HasSuffix(part[len(part)-1].Text, "esc to cancel")) {
			t.Errorf("%s: it can go on: %v, and the part is %v", name, p.Moves, p.Part)
		}
		if ended := map[string]string{"[true]": "answered", "[false]": "declined"}[fmt.Sprint(p.Ends)]; ended != want.Ended {
			t.Errorf("%s: it ended with %v, want %q", name, p.Ends, want.Ended)
		}
	}
}

// Where a label ends is only in the colours, because the record names no question but the first.
func TestALabelIsToldFromItsDescription(t *testing.T) {
	t.Parallel()
	all := several(t)
	for name, want := range map[string]core.Prompt{
		"first-again": {Request: "Which page should be ready first?", ByHand: []string{"Type something else"}, Answers: []core.Answer{
			{Key: "1", Text: "Search", More: "Build the product search page first."},
			{Key: "2", Text: "Cart", More: "Build the shopping cart page first.", Given: true},
			{Key: "3", Text: "Checkout", More: "Build the checkout page first."},
		}},
		"own-again": {Request: "What should the shop be called?", ByHand: []string{"7 roses"}, Answers: []core.Answer{
			{Key: "1", Text: "Garden", More: `Name the shop "Garden".`}, {Key: "2", Text: "Little shop", More: `Name the shop "Little shop".`},
		}},
		"many-one": {Request: "Which pages should be ready first?", ByHand: []string{"Type something else"}, Answers: []core.Answer{
			{Key: "1", Text: "Search", More: "The product search page"},
			{Key: "2", Text: "Cart", More: "The shopping cart page", Given: true},
			{Key: "3", Text: "Checkout", More: "The checkout and payment page"},
		}},
		"narrow-second": {Request: "Which one do you prefer? (main colour)", ByHand: []string{"Type something else"}, Answers: []core.Answer{
			{Key: "1", Text: "One", More: "Option one for the shop's main colour scheme, warm and inviting tones throughout."},
			{Key: "2", Text: "Two", More: "Option two for the shop's main colour scheme, cool and calm tones throughout."},
		}},
	} {
		if p := all.read(name); p.Request != want.Request || !slices.Equal(p.Answers, want.Answers) || !slices.Equal(p.ByHand, want.ByHand) {
			t.Errorf("%s: got %q, %+v, %q", name, p.Request, p.Answers, p.ByHand)
		}
	}
	if got := all.read("narrow-third").Steps; !slices.Equal(got, []core.Step{{Title: "First pages."}, {Title: "Main colour."}, {Title: "Name of shop"}, {Title: "Opening day."}}) {
		t.Errorf("the titles are %+v", got)
	}
}

// What Lens expects of the row for own words, before and after the words are in it, is what the real program draws.
func TestOwnWordsInADialog(t *testing.T) {
	t.Parallel()
	all := several(t)
	open, row := all.read("third"), all.read("own-row")
	if open.Blank.Name != "Type something else" || open.Blank.Ready || !row.Blank.Ready || !row.Blank.Same(open.Blank) || row.Page() != open.Page() {
		t.Errorf("got %+v and then %+v", open.Blank, row.Blank)
	}
	d, why := find(all["own-text"].seen.Lines, true)
	if want := row.Blank.Before + "7roses" + row.Blank.After; why != "" || between(all["own-text"].seen, d.part) != want {
		t.Errorf("%q, it shows\n%s\nand not\n%s", why, between(all["own-text"].seen, d.part), want)
	}
	// No capture shows them for a question that has an answer already, or that takes several.
	for _, name := range []string{"first-again", "own-again", "many", "many-one", "own-text", "many-own-row", "last"} {
		if p := all.read(name); p.Blank != (core.Blank{}) {
			t.Errorf("%s: own words can be written there: %+v", name, p.Blank)
		}
	}
}

// The colours say which question is open, and the record has to agree, also while the cursor is in the row for own words.
func TestInvariant1TheRecordIsComparedInTheRowForOwnWordsToo(t *testing.T) {
	t.Parallel()
	seen := several(t)["own-row"].seen
	seen.Before, seen.After = slices.Clone(seen.Before), slices.Clone(seen.After)
	for _, r := range [][]core.Record{seen.Before, seen.After} {
		r[0].Msg = "answer: What should the shop be called? (Garden · Little shop)"
	}
	if p := pageOf(seen); p.Refusal != whichOpen || p.Blank.Name != "" || p.Moves {
		t.Errorf("the record names the third question as the first, and it is refused with %q, %+v", p.Refusal, p.Blank)
	}
}

// swap changes one line of a capture, in its text and in what the terminal gave.
// What stands in the row for own words is for the pane, nothing ticked is nothing to submit, and a wide pane names more keys.
func TestOneQuestionThatTakesSeveral(t *testing.T) {
	t.Parallel()
	all := several(t)
	const box, on = "[ ] ", "[✔] "
	own := swap(t, all["alone-one"].seen, box+"\x1b[0m\x1b[38;2;168;168;168mType something else", on+"roses")
	none := swap(t, swap(t, all["alone-submit"].seen, "[✔]", "[ ]"), "[✔]", "[ ]")
	wide := swap(t, all["alone-one"].seen, "space to toggle", "↑/↓ to navigate · space to toggle")
	other := swap(t, all["alone-one"].seen, "Checkout", "Payment")
	for name, x := range map[string]struct {
		seen core.Seen
		why  string
	}{"own words": {own, typed}, "nothing is ticked": {none, notAll}, "a wide pane": {wide, ""}, "another answer": {other, mismatch}} {
		if p := pageOf(x.seen); p.Refusal != x.why || len(p.Answers) > 0 != (x.why == "") {
			t.Errorf("%s: refused with %q, offers %+v", name, p.Refusal, p.Answers)
		}
	}
}

func swap(t *testing.T, seen core.Seen, old, with string) core.Seen {
	t.Helper()
	seen.Lines = slices.Clone(seen.Lines)
	for i, l := range slices.Backward(seen.Lines) {
		if strings.Contains(l.Raw, old) {
			seen.Lines[i] = drawn(strings.Replace(l.Raw, old, with, 1))
			return seen
		}
	}
	t.Fatalf("%q is not there", old)
	return seen
}

func drawn(raw string) core.Line {
	var b strings.Builder
	for _, c := range cells(raw) {
		b.WriteRune(c.r)
	}
	return core.Line{Text: b.String(), Raw: raw}
}

// Invariant 1: a page is taken for a question only if its title alone looks like the open one, and the first question only
// if the record names it too.
func TestInvariant1WhichQuestionIsOpenIsNeverGuessed(t *testing.T) {
	t.Parallel()
	all := several(t)
	const on, off = "\x1b[0m\x1b[1m\x1b[7m", "\x1b[0m"
	for name, x := range map[string]struct{ of, old, new string }{
		"no title is marked":          {"second", on, ""},
		"only bold":                   {"second", on, off + "\x1b[1m"},
		"only inverse":                {"second", on, off + "\x1b[7m"},
		"two are marked":              {"second", " Pages ", on + " Pages " + off},
		"half of one":                 {"second", on + " Colour ", on + " Col" + off + "our "},
		"the first, and not its text": {"second", " Pages \x1b[1C" + on + " Colour \x1b[2C" + off, on + " Pages " + off + "\x1b[1C Colour   "},
		"its text, and not the first": {"first", on + " Pages \x1b[2C" + off + "Colour", " Pages " + on + "\x1b[1C Colour " + off},
		"another mark":                {"chosen", "✔", "✗"},
		"a title cut off":             {"second", "Pages", "Pag…"},
		"no last page":                {"second", "Submit", ""},
		"one question":                {"second", "Name\x1b[3C", ""},
	} {
		seen := swap(t, all[x.of].seen, x.old, x.new)
		if name == "one question" {
			seen = swap(t, seen, " Pages \x1b[1C", "")
		}
		if p := pageOf(seen); p.Refusal == "" || p.At != 0 || p.Moves || p.Part != (core.Part{}) || len(p.Steps) > 0 {
			t.Errorf("%s: page %d of %+v, %q, %q", name, p.At, p.Steps, offered(p), p.Refusal)
		}
	}
	for _, msg := range []string{"answer: Which colour? (Blue · Green)", "answer: Which page should be ready first? (Search · Cart)", "answer: Which page should be ready last? (Search · Cart · Checkout)"} {
		seen := all["first"].seen
		r := seen.Before[0]
		r.Msg = msg
		seen.Before, seen.After = []core.Record{r}, []core.Record{r}
		if p := pageOf(seen); p.At != 0 || len(p.Answers) > 0 || p.Refusal == "" {
			t.Errorf("the record says %q, and Lens takes it for page %d", msg, p.At)
		}
	}
}

// One question is refused, and the others can still be reached.
func TestAPageThatNoCaptureShowsIsNotAnswered(t *testing.T) {
	t.Parallel()
	all := several(t)
	const dim, green, off = "\x1b[38;2;168;168;168m", "\x1b[38;2;78;186;101m", "\x1b[0m"
	for name, x := range map[string]struct{ of, old, new, want string }{
		"a mark on another answer too":   {"first-again", "Search", "Search " + off + green + "✔", unreadable},
		"no mark, but the title has it":  {"first-again", " " + off + green + "✔" + off, "", unreadable},
		"a mark, but the title has none": {"second", "Green", "Green " + off + green + "✔" + off, unreadable},
		"a label in two looks":           {"second", "Green", "Gr" + dim + "een", unreadable},
		"a label like a description":     {"second", "Green", off + dim + "Green", unreadable},
		"a row for a talk":               {"second", "3. Type something else", "3. Chat about this", unreadable},
		"words in the row":               {"second", "3. Type something else", "3. " + off + "Red", typed},
		"another box":                    {"many", "[\x1b[1C]\x1b[1CCart", "[x]\x1b[1CCart", unreadable},
		"a tick, and no mark":            {"many", "[\x1b[1C]\x1b[1CCart", "[✔]\x1b[1CCart", unreadable},
		"no Next":                        {"many", "Next", "Then", unreadable},
		"a review of another question":   {"last", "Colour:", "Colours:", unreadable},
		"an answer that is cut":          {"last", "7 roses", "7 ros…", longAnswer},
		"no answer, but a mark":          {"last", "Blue", dim + "Not answered", unreadable},
		"an answer, but no mark":         {"last-one", dim + "Not answered", "Blue", unreadable},
		"another way to submit":          {"last", "Submit answers", "Submit all", unreadable},
		"the cursor on Cancel":           {"last", "❯", " ", unreadable},
	} {
		p := pageOf(swap(t, all[x.of].seen, x.old, x.new))
		if p.Refusal != x.want || len(p.Answers) > 0 || p.At != all.read(x.of).At {
			t.Errorf("%s: page %d, %q, %q", name, p.At, offered(p), p.Refusal)
		}
	}
	// An answer that goes on in a second line.
	seen := all["last"].seen
	seen.Lines = slices.Clone(seen.Lines)
	i := slices.IndexFunc(seen.Lines, func(l core.Line) bool { return strings.Contains(l.Text, "7 roses") })
	seen.Lines = slices.Insert(seen.Lines, i+1, drawn("\x1b[11Cand more"))
	if p := pageOf(seen); p.Refusal != longAnswer || len(p.Answers) > 0 || len(p.Review) > 0 {
		t.Errorf("a long answer: %q, %q, %q", p.Refusal, offered(p), p.Review)
	}
}

// An answer goes on in a second row only where its next word had no room, and looks as the capture of one does. Whatever
// else stands below an answer is not a part of it for certain.
func TestAnAnswerInTwoRowsIsReadOnlyIfItIsCertain(t *testing.T) {
	t.Parallel()
	all := several(t)
	const first, second = "Bolsas\x1b[1Cde", "           couro"
	for name, x := range map[string]struct{ old, new, reads string }{
		"as captured":                    {first, first, `"Vestidos \"festa\"", Bolsas de couro`},
		"one column is left":             {first, first + "z", `"Vestidos \"festa\"", Bolsas dez couro`},
		"no column is left":              {first, first + "zz", ""}, // it may be one word that was cut in two
		"the next word had room":         {second, "           c", ""},
		"a sign that may be wider":       {first, "Bolsas 界", ""},
		"a wider sign in the second row": {second, "           界界", ""},
		"one column to the right":        {second, " " + second, ""},
		"one column to the left":         {second, second[1:], ""},
		"in another look":                {second, "           \x1b[1mcouro", ""},
		"a note":                         {second, "           Note: couro", ""},
	} {
		seen := swap(t, all["wrapped-last"].seen, x.old, x.new)
		p := pageOf(seen)
		if x.reads == "" {
			want := longAnswer
			if name == "a note" {
				want = aNote
			}
			if p.Refusal != want || len(p.Answers) > 0 || len(p.Review) > 0 || !p.Moves {
				t.Errorf("%s: %q, %q, %q", name, p.Refusal, offered(p), p.Review)
			}
		} else if p.Refusal != "" || len(p.Review) != 4 || p.Review[0] != x.reads {
			t.Errorf("%s: %q, %q", name, p.Refusal, p.Review)
		}
	}
	// No capture shows an answer in three rows.
	seen := all["wrapped-last"].seen
	i := slices.IndexFunc(seen.Lines, func(l core.Line) bool { return l.Text == second })
	seen.Lines = slices.Insert(slices.Clone(seen.Lines), i, drawn("           e carteiras de couro vegetal"))
	if p := pageOf(seen); p.Refusal != longAnswer || len(p.Answers) > 0 {
		t.Errorf("three rows: %q, %q", p.Refusal, p.Review)
	}
}

// Words that were replaced by a listed answer stand below it as a note, and are sent with it. Only one that can be read
// whole is shown.
func TestANoteIsReadOnlyIfItIsCertain(t *testing.T) {
	t.Parallel()
	all := several(t)
	const one, answer = "           Note: 3 \"in May\"\x1b[1C(56)", "Barro \"vermelho\" "
	const row, two = "            Note: 4 of\x1b[1Cthem,\x1b[1Cbut\x1b[1C\"later\"", "            (no. 83)"
	for name, x := range map[string]struct{ of, old, new, reads string }{
		"in one row":                      {"note-last", one, one, `3 "in May" (56)`},
		"the answer had room for it":      {"note-last", answer, answer[:len(answer)-1] + "1234567", `3 "in May" (56)`},
		"it may belong to the answer":     {"note-last", answer, answer[:len(answer)-1] + "12345678901234", ""},
		"nothing in it":                   {"note-last", one, "           Note:", ""},
		"it is cut":                       {"note-last", one, "           Note: 3 \"in Ma…", ""},
		"one column to the right":         {"note-last", one, " " + one, ""},
		"one column to the left":          {"note-last", one, one[1:], ""},
		"in another look":                 {"note-last", one, "           \x1b[2mNote: 3", ""},
		"bold at its end":                 {"note-last", one, "           Note: 3 \x1b[1min May", ""},
		"a sign that may be wider":        {"note-last", one, "           Note: 界", ""},
		"such a sign in the answer":       {"note-last", answer, "Barro 界", ""},
		"in two rows":                     {"note-middle-last", two, two, `4 of them, but "later" (no. 83)`},
		"one column is left":              {"note-middle-last", row, row + "zzz", `4 of them, but "later"zzz (no. 83)`},
		"no column is left":               {"note-middle-last", row, row + "zzzz", ""}, // it may be one word that was cut in two
		"the next word had room":          {"note-middle-last", two, "            (n. 83)", ""},
		"the second row further right":    {"note-middle-last", two, " " + two, ""},
		"a wider sign in its second row":  {"note-middle-last", two, "            (界界)", ""},
		"the second row is a note itself": {"note-middle-last", two, "            Note: 83", ""},
	} {
		p := pageOf(swap(t, all[x.of].seen, x.old, x.new))
		if x.reads == "" {
			if p.Refusal != aNote && p.Refusal != longAnswer || len(p.Answers) > 0 || p.Review != nil || p.Notes != nil || !p.Moves {
				t.Errorf("%s: %q, %q, %q, %q", name, p.Refusal, offered(p), p.Review, p.Notes)
			}
		} else if p.Refusal != "" || strings.Join(p.Notes, "") != x.reads {
			t.Errorf("%s: %q, %q", name, p.Refusal, p.Notes)
		}
	}
	// No capture shows one in three rows, or below an answer that has two.
	for name, x := range map[string]struct{ of, before, row string }{
		"three rows":          {"note-middle-last", two, `            and "then" some more of them`},
		"below a long answer": {"wrapped-last", "  \x1b[0m\x1b[1mPreço:", "           Note: 3"},
	} {
		seen := all[x.of].seen
		i := slices.IndexFunc(seen.Lines, func(l core.Line) bool { return strings.HasPrefix(l.Raw, x.before) })
		seen.Lines = slices.Insert(slices.Clone(seen.Lines), i, drawn(x.row))
		if p := pageOf(seen); p.Refusal != aNote && p.Refusal != longAnswer || len(p.Answers) > 0 {
			t.Errorf("%s: %q, %q", name, p.Refusal, p.Notes)
		}
	}
}

// A page with another note is another page, or a tap for the one could submit the other.
func TestInvariant1AnotherNoteIsAnotherPage(t *testing.T) {
	t.Parallel()
	seen := several(t)["note-sent-last"].seen
	if p, q := pageOf(seen), pageOf(swap(t, seen, "\x1b[1CMay", "\x1b[1CJune")); p.Refusal+q.Refusal != "" || p.Same(q) || !p.Same(p) {
		t.Errorf("refused with %q and %q, the same: %v", p.Refusal, q.Refusal, p.Same(q))
	}
}

// Whatever line of a capture is lost, doubled or from another page, Lens never says something that is not on the page.
func TestDamagedPagesNeverMislead(t *testing.T) {
	t.Parallel()
	all := several(t)
	names := []string{}
	for name := range all {
		if all[name].Want.At > 0 {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	offers := 0
	check := func(name, what string, lines []core.Line) {
		seen := all[name].seen
		seen.Lines = lines
		p, whole := pageOf(seen), all.read(name)
		if len(p.Answers) == 0 {
			return
		}
		offers++
		if p.At != whole.At && !strings.HasPrefix(what, "mixed") {
			t.Errorf("%s, %s: page %d, want %d", name, what, p.At, whole.At)
		}
		drawn := strings.Join(strings.Fields(texts(lines)), " ")
		if a := p.Answers[0]; a.Key == core.Enter { // the row that submits has no number
			for said := range strings.SplitSeq(p.Review[0], ", ") {
				if !strings.Contains(drawn, "[✔] "+said) || !strings.Contains(drawn, "❯ Submit") {
					t.Errorf("%s, %s: submits %q", name, what, p.Review)
				}
			}
			return
		}
		for i, a := range p.Answers {
			if a.Key != strconv.Itoa(i+1) || !strings.Contains(drawn, a.Key+". "+a.Text) && !strings.Contains(drawn, a.Key+". [ ] "+a.Text) && !strings.Contains(drawn, a.Key+". [✔] "+a.Text) {
				t.Errorf("%s, %s: offers %+v", name, what, a)
			}
		}
		if p.Last() && (len(p.Unanswered()) > 0 || len(p.Review) != len(p.Steps)) {
			t.Errorf("%s, %s: submits %+v with %q", name, what, p.Steps, p.Review)
		}
		for i, said := range p.Review {
			if !strings.Contains(drawn, p.Steps[i].Title+": "+said) {
				t.Errorf("%s, %s: reads %q", name, what, said)
			}
			if note := p.Notes[i]; note != "" && !strings.Contains(drawn, said+" Note: "+note) {
				t.Errorf("%s, %s: reads the note %q", name, what, note)
			}
		}
	}
	for _, name := range names {
		lines := all[name].seen.Lines
		top := slices.IndexFunc(lines, func(l core.Line) bool { return l.Text != "" })
		for i := top; i < len(lines); i++ {
			if strings.TrimSpace(lines[i].Text) == "" {
				continue
			}
			check(name, "without line "+strconv.Itoa(i), slices.Delete(slices.Clone(lines), i, i+1))
			check(name, "twice line "+strconv.Itoa(i), slices.Insert(slices.Clone(lines), i, lines[i]))
		}
		for _, other := range names { // the upper part of one page and the lower part of another
			next := all[other].seen.Lines
			for i := top; i < min(len(lines), len(next)); i++ {
				check(name, "mixed with "+other+" from "+strconv.Itoa(i), slices.Concat(lines[:i], next[i:]))
			}
		}
	}
	if offers < 50 {
		t.Errorf("only %d of them were offered, so this proves little", offers)
	}
}
