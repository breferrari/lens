package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/breferrari/lens/internal/core"
	"github.com/breferrari/lens/internal/record"
	"github.com/breferrari/lens/internal/screen"
)

// What Lens says is in the log only if it is in the list. So everything that begins a note, and every reason to offer no
// answers, has to be there.
func TestTheLogKnowsWhatLensSays(t *testing.T) {
	t.Parallel()
	var said []string
	add := func(e ast.Expr) {
		var first ast.Expr // the first text in it: what stands before may be a variable, as in name + "this pane is as large as before"
		for {
			b, ok := e.(*ast.BinaryExpr)
			if !ok {
				break
			}
			if _, ok := b.Y.(*ast.BasicLit); ok {
				first = b.Y
			}
			e = b.X
		}
		if _, ok := e.(*ast.BasicLit); !ok && first != nil {
			e = first
		}
		if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
			if s, err := strconv.Unquote(l.Value); err != nil {
				t.Error(err)
			} else if strings.Trim(s, ".: ") != "" && s != "that " { // that one goes on with the kind of what was copied
				said = append(said, s)
			}
		}
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range append(files, "../claude/prompt.go") {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, to := range n.Lhs {
					if s, ok := to.(*ast.SelectorExpr); ok && s.Sel.Name == "Note" && len(n.Rhs) == len(n.Lhs) {
						add(n.Rhs[i])
					}
					if _, ok := to.(*ast.Ident); ok && len(n.Rhs) == len(n.Lhs) { // the beginning of a sentence, such as "Zoom: "
						if l, ok := n.Rhs[i].(*ast.BasicLit); ok && strings.HasSuffix(l.Value, `: "`) {
							add(l)
						}
					}
				}
			case *ast.KeyValueExpr:
				if k, ok := n.Key.(*ast.Ident); ok && k.Name == "note" { // of a stepped
					add(n.Value)
				}
			case *ast.GenDecl:
				if n.Tok == token.CONST && strings.HasSuffix(p, "prompt.go") && n.Specs[0].(*ast.ValueSpec).Names[0].Name == "notAsking" {
					for _, s := range n.Specs {
						for _, v := range s.(*ast.ValueSpec).Values {
							if l, ok := v.(*ast.BasicLit); ok && strings.Contains(l.Value, " ") {
								add(v)
							}
						}
					}
				}
			}
			return true
		})
	}
	if len(said) < 30 {
		t.Errorf("found only %d sentences", len(said))
	}
	for _, s := range said {
		if got := reason("what", s); record.Same(got) == record.Same([]record.Fact{record.List("what", []record.Word{"something else"}), record.Text("rest", s)}) {
			t.Errorf("the log does not know %q", s)
		}
	}
}

// The kind of a page is a word of Lens, and what it is about is not.
func TestTheLogNamesTheKindOfAPage(t *testing.T) {
	t.Parallel()
	for want, d := range map[string]*core.Document{
		"home": nil, "document": {}, "pull request": {Pull: &core.Pull{}}, "board": {Board: &core.Board{}}, "task": {Board: &core.Board{}, Task: &core.Task{}},
	} {
		l := new(loop)
		l.view.Doc = d
		if got := record.Same([]record.Fact{l.where()}); got != "page="+want+"\n" {
			t.Errorf("%s is %q", want, got)
		}
	}
	l := new(loop)
	if l.view.News = new(screen.News); record.Same([]record.Fact{l.where()}) != "page=what is new\n" {
		t.Errorf("what is new is %q", record.Same([]record.Fact{l.where()}))
	}
}

func TestAReasonLeavesOutWhatIsFromOutside(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"could not open zanzibar: it is gone":                         "what=could not open\nrest=21:",
		"could not open Follow-up.md":                                 "what=could not open\nrest=13:",
		"could not search the notes: zanzibar":                        "what=could not search the notes\nrest=8:",
		"not shown: no Rex app shows Lens":                            "what=not shown, no Rex app shows Lens\n",
		"could not open task SHOP-1: it is not on the board any more": "what=could not open\n",
		"zanzibar asks something":                                     "what=something else\nrest=23:",
	} {
		if got := record.Same(reason("what", text)); !strings.HasPrefix(got, want) || strings.Contains(got, "zanzibar") {
			t.Errorf("%q gives %q", text, got)
		}
	}
}
