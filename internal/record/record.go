// Package record writes down what Lens decides, one line for each thing, so that a fault can be looked up afterwards.
// It never holds a text from outside: a fact is a word of Lens, a number, or a sign that stands for a text.
package record

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/breferrari/lens/internal/core"
)

// Word is a word or a sentence of Lens. A constant becomes one by itself. A variable with a text in it does not, and that
// keeps what sessions say out of the file. A test looks for conversions.
type Word string

// Fact is something about what happened.
type Fact struct {
	name  Word
	value func(key []byte) string
}

func plain(name Word, v string) Fact { return Fact{name, func([]byte) string { return v }} }

// Is is a fact in the words of Lens.
func Is(name, value Word) Fact { return plain(name, string(value)) }

// List is several words.
func List(name Word, values []Word) Fact {
	var all []string
	for _, v := range values {
		all = append(all, string(v))
	}
	return plain(name, strings.Join(all, ", "))
}

// Count is a number.
func Count(name Word, n int) Fact { return plain(name, strconv.Itoa(n)) }

// Yes is yes or no.
func Yes(name Word, is bool) Fact {
	if is {
		return plain(name, "yes")
	}
	return plain(name, "no")
}

// Text stands for a text: how long it is, and a sign that is the same for the same text in one recording.
func Text(name Word, text string) Fact {
	return Fact{name, func(key []byte) string { return strconv.Itoa(utf8.RuneCountInString(text)) + ":" + sign(key, text) }}
}

// ID stands for the name of something, such as a session. Without one it is "none".
func ID(name Word, id string) Fact {
	return Fact{name, func(key []byte) string {
		if id == "" {
			return "none"
		}
		return sign(key, id)
	}}
}

// IDs is ID for a list, in its order.
func IDs(name Word, ids []string) Fact {
	return Fact{name, func(key []byte) string {
		var out []string
		for _, id := range ids {
			out = append(out, sign(key, id))
		}
		return strings.Join(out, ",")
	}}
}

// Counts is a list of numbers, or "none".
func Counts(name Word, all []int) Fact {
	var out []string
	for _, n := range all {
		out = append(out, strconv.Itoa(n))
	}
	if len(out) == 0 {
		return Is(name, "none")
	}
	return plain(name, strings.Join(out, ","))
}

// Same is a text that is the same for the same facts, to find out whether something changed. It is not for the file.
func Same(facts []Fact) string {
	var b strings.Builder
	for _, f := range facts {
		b.WriteString(string(f.name) + "=" + f.value(nil) + "\n")
	}
	return b.String()
}

var version = regexp.MustCompile(`^[(0-9A-Za-z][0-9A-Za-z.+()_-]{0,79}$`)

// Version is that of a program. Anything that does not look like one is "unknown".
func Version(name Word, v string) Fact {
	if !version.MatchString(v) {
		v = "unknown"
	}
	return plain(name, v)
}

const said = 300 // characters of an error

// Said is an error in the terminal's own words, the one text that comes from outside. Only the part that talks to the
// terminal may use it. A test sees to that.
func Said(name Word, text string) Fact {
	text = strings.Join(strings.Fields(core.Clean(text)), " ")
	if r := []rune(text); len(r) > said {
		text = string(r[:said])
	}
	return plain(name, text)
}

// sign cannot be tried out by somebody who has only the file, because the key is not in it.
func sign(key []byte, text string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(text))
	return hex.EncodeToString(h.Sum(nil))[:8]
}

const (
	full = 4_990_000 // bytes of one file, and a line. There are two at most, and both together stay below 10 MB
	name = "lens.log"
	old  = "lens.old.log"
)

// Log is where it is written. It does nothing until it is started, and a nil one never does anything.
type Log struct {
	Dir    string
	Now    func() time.Time // nil means the clock
	Broken func(error)      // is told, once and from beside, that a line could not be written and that it has stopped

	mu    sync.Mutex
	file  *os.File
	size  int
	key   []byte
	about []Fact // what ran where: Lens and the terminal
	pane  []Fact
	since time.Time
	full  int // for tests; 0 means full
}

// Dir is the folder for it: where macOS keeps what programs write down.
func Dir(home string) string { return filepath.Join(home, "Library", "Logs", "Lens") }

// Path is the file.
func (l *Log) Path() string { return filepath.Join(l.Dir, name) }

// On says whether it records, and since when.
func (l *Log) On() (time.Time, bool) {
	if l == nil {
		return time.Time{}, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.since, l.file != nil
}

// Start begins a recording, with signs of its own.
func (l *Log) Start(about ...Fact) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		return nil
	}
	l.key, l.about, l.since = make([]byte, 32), about, l.now()
	if _, err := rand.Read(l.key); err != nil {
		return err
	}
	if err := l.open(); err != nil {
		return err
	}
	if err := l.begin(false); err != nil {
		l.end()
		return err
	}
	return nil
}

// Stop ends it. The file stays.
func (l *Log) Stop(by Word) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.line("stop", Is("by", by))
	}
	l.end()
}

// Add writes a line, if it records.
func (l *Log) Add(what Word, facts ...Fact) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.line(what, facts...)
}

// Pane says what the pane is like now. It is written with the start, and when something about it changed.
func (l *Log) Pane(facts ...Fact) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	same := len(facts) == len(l.pane)
	for i := range facts {
		same = same && facts[i].value(nil) == l.pane[i].value(nil)
	}
	if l.pane = facts; !same {
		l.line("pane", facts...)
	}
}

func (l *Log) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Log) open() error {
	if err := os.MkdirAll(l.Dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(l.Dir, 0o700); err != nil { // it may have been there already, open to others
		return err
	}
	f, err := os.OpenFile(l.Path(), os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		return err
	}
	at, err := f.Stat()
	if err == nil && !at.Mode().IsRegular() {
		err = errors.New("there is something else in its place")
	}
	if err == nil {
		err = f.Chmod(0o600)
	}
	if err != nil {
		return errors.Join(err, f.Close())
	}
	l.file, l.size = f, int(at.Size())
	return nil
}

func (l *Log) end() {
	if l.file != nil {
		_ = l.file.Close() // each line was written on its own, and its error was seen then
	}
	l.file, l.key = nil, nil
}

func (l *Log) begin(on bool) error {
	facts := append([]Fact{plain("date", l.now().Format(time.DateOnly))}, l.about...)
	return l.write("start", append(append(facts, Yes("goes-on", on)), l.pane...))
}

func (l *Log) line(what Word, facts ...Fact) {
	if l.file == nil {
		return
	}
	err := l.room()
	if err == nil {
		err = l.write(what, facts)
	}
	if err != nil {
		l.end()
		if l.Broken != nil {
			go l.Broken(err)
		}
	}
}

// room makes a full file the older one of two, and begins a new one.
func (l *Log) room() error {
	most := l.full
	if most == 0 {
		most = full
	}
	if l.size < most {
		return nil
	}
	if err := l.file.Close(); err != nil {
		return err
	}
	l.file = nil
	if err := os.Rename(l.Path(), filepath.Join(l.Dir, old)); err != nil {
		return err
	}
	if err := l.open(); err != nil {
		return err
	}
	return l.begin(true)
}

func (l *Log) write(what Word, facts []Fact) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", l.now().Format("15:04:05.000"), what)
	for _, f := range facts {
		v := f.value(l.key)
		if v == "" || strings.ContainsAny(v, " \"=\\") || strconv.Quote(v) != `"`+v+`"` {
			v = strconv.Quote(v)
		}
		fmt.Fprintf(&b, " %s=%s", f.name, v)
	}
	b.WriteByte('\n')
	n, err := l.file.WriteString(b.String())
	l.size += n
	return err
}
