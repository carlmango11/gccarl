package parser

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGeneratedParser(t *testing.T) {
	const gr = `main:
  main:statement*
statement:
  short:NUM
  sum:NUM PLUS NUM SEMI?
  group:LPAREN statement+ RPAREN
  pair:IDEN IDEN
  list:LSQUARE NUM* NUM RSQUARE
  ones:LESS_THAN NUM+ GREATER_THAN
`
	const tests = `package example
import ("testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestRuntime(t *testing.T) {
 if len(TokenDefinitions) == 0 || TokenDefinitions[0].Name != "IDEN" { t.Fatal("missing exported token definitions") }
 for _, text := range []string{"1 + 2;", "3 + 4"} {
  tree, err := Parse(tokens.NewReader(TokenDefinitions, text))
  if err != nil { t.Fatal(err) }
  if len(tree.Main.Statement) != 1 { t.Fatal(tree) }
  sum := tree.Main.Statement[0].Sum
  if sum == nil || string(sum.NUM0) != text[:1] || string(sum.NUM1) != text[4:5] { t.Fatalf("wrong sum: %#v", sum) }
 }
 tree, err := Parse(tokens.NewReader(TokenDefinitions, "(1 2)"))
 if err != nil || len(tree.Main.Statement[0].Group.Statement) != 2 { t.Fatalf("group: %#v %v", tree, err) }
 tree, err = Parse(tokens.NewReader(TokenDefinitions, "foo bar"))
 if err != nil || tree.Main.Statement[0].Pair.IDEN0 != "foo" || tree.Main.Statement[0].Pair.IDEN1 != "bar" { t.Fatalf("pair: %#v %v", tree, err) }
 tree, err = Parse(tokens.NewReader(TokenDefinitions, "[1 2 3]"))
 if err != nil || len(tree.Main.Statement[0].List.NUM0) != 2 || tree.Main.Statement[0].List.NUM1 != "3" {t.Fatalf("list: %#v %v",tree,err)}
 tree, err = Parse(tokens.NewReader(TokenDefinitions, "<1 2>"))
 if err != nil || len(tree.Main.Statement[0].Ones.NUM) != 2 {t.Fatalf("ones: %#v %v",tree,err)}
 tree, err = Parse(tokens.NewReader(TokenDefinitions, ""))
 if err != nil || len(tree.Main.Statement) != 0 { t.Fatalf("empty: %#v %v", tree, err) }
 for _, text := range []string{"1 +", "()", "1;", "@", "(1", "[]", "<>"} {
  if tree, err := Parse(tokens.NewReader(TokenDefinitions, text)); err == nil || tree != nil { t.Fatalf("accepted %q: %#v", text, tree) }
 }
}
func TestReaderPosition(t *testing.T) {
 reader := tokens.NewReader(TokenDefinitions, "skip 5 + 6")
 if _,err:=reader.Next();err!=nil {t.Fatal(err)}
 tree,err:=Parse(reader)
 if err!=nil || tree.Main.Statement[0].Sum.NUM1!="6" {t.Fatalf("reader position: %v %v",tree,err)}
 tree,err=Parse(reader)
 if err!=nil || len(tree.Main.Statement)!=0 {t.Fatalf("reader was not consumed: %v %v",tree,err)}
}
func TestIndependentCalls(t *testing.T) {
 for i:=0; i<8; i++ { t.Run("parse",func(t *testing.T){ t.Parallel(); tree,err:=Parse(tokens.NewReader(TokenDefinitions, "5 + 6")); if err!=nil || tree.Main.Statement[0].Sum.NUM1!="6" {t.Fatalf("%v %v",tree,err)} }) }
}
`
	runGeneratedTests(t, gr, tests)
}

func runGeneratedTests(t *testing.T, gr, tests string) {
	t.Helper()
	p, err := New(strings.NewReader(gr), false)
	require.NoError(t, err)
	out := t.TempDir()
	require.NoError(t, p.Generate(strings.NewReader(tokenDef), out, "example"))
	module, err := filepath.Abs("..")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(out, "go.mod"), []byte("module generatedtest\n\ngo 1.25\nrequire github.com/carlmango11/gccarl/gccarl v0.0.0\nreplace github.com/carlmango11/gccarl/gccarl => "+module+"\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(out, "example", "parser_test.go"), []byte(tests), 0600))
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = out
	cmd.Env = append(os.Environ(), "GOWORK=off")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}

func TestRejectUnsupportedGrammars(t *testing.T) {
	for _, tc := range []struct{ name, grammar, want string }{
		{"left recursion", "main:\n  main:main NUM\n", "left recursion"},
		{"indirect left recursion", "main:\n  main:other\nother:\n  a:main\n", "left recursion"},
		{"nullable prefix recursion", "main:\n  main:item main NUM\nitem:\n  a:IDEN?\n", "left recursion"},
		{"nullable repetition", "main:\n  main:item*\nitem:\n  a:NUM?\n", "nullable"},
		{"missing main", "other:\n  a:NUM\n", "main rule"},
		{"unknown token", "main:\n  main:UNKNOWN\n", "undefined token"},
		{"colliding option", "main:\n  type:NUM\n", "option field"},
		{"colliding rules", "main:\n  main:main-type\nmain-type:\n  a:NUM\n", "duplicate generated identifier"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := New(strings.NewReader(tc.grammar), false)
			require.NoError(t, err)
			err = p.Generate(strings.NewReader(tokenDef), t.TempDir(), "example")
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestGeneratedNullableAndAmbiguous(t *testing.T) {
	runGeneratedTests(t, `main:
  number:NUM extra? PLUS*
  duplicate:NUM
  third:NUM
  empty:item
item:
  value:IDEN?
extra:
  value:IDEN
`, `package example
import ("encoding/json"; "testing"; "strings"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestNullableAndAmbiguous(t *testing.T) {
 tree,err:=Parse(tokens.NewReader(TokenDefinitions, ""))
 if err!=nil || tree.Empty==nil || tree.Empty.Item.Value.IDEN!="" {t.Fatalf("nullable: %#v %v",tree,err)}
 tree,err=Parse(tokens.NewReader(TokenDefinitions, "name"))
 if err!=nil || tree.Empty.Item.Value.IDEN!="name" {t.Fatalf("nonempty: %#v %v",tree,err)}
 tree,err=Parse(tokens.NewReader(TokenDefinitions, "1"))
 if tree!=nil || err==nil {t.Fatalf("ambiguous: %#v %v",tree,err)}
 const prefix="ambiguous input: multiple complete parses\n"
 if !strings.HasPrefix(err.Error(),prefix) {t.Fatalf("missing alternatives: %v",err)}

 if strings.Contains(err.Error(), ": null") {t.Fatalf("null fields in alternatives: %v",err)}

 var alternatives []*Main
 if decodeErr:=json.Unmarshal([]byte(strings.TrimPrefix(err.Error(),prefix)),&alternatives);decodeErr!=nil {t.Fatal(decodeErr)}
 if len(alternatives)!=3 {t.Fatalf("expected all three complete parses, got %d",len(alternatives))}
 if alternatives[0].Type!=MainTypeNumber || alternatives[0].Number.NUM!="1" || alternatives[1].Type!=MainTypeDuplicate || alternatives[1].Duplicate.NUM!="1" || alternatives[2].Type!=MainTypeThird || alternatives[2].Third.NUM!="1" {t.Fatalf("incorrect alternatives: %v",err)}
}
`)
}

func TestGeneratedUnexpectedTokenLine(t *testing.T) {
	runGeneratedTests(t, "main:\n  main:NUM*\n", `package example
import ("strings"; "testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestSourceLine(t *testing.T) {
 for _,tc:=range []struct{text,line string}{
  {"  + 1\n", "  + 1"},
  {"1\n\t2 + 3  \n4", "\t2 + 3  "},
  {"1\n  2 +", "  2 +"},
  {"1\n  2 2\n  2 + 2", "  2 + 2"},
 } {
  _,err:=Parse(tokens.NewReader(TokenDefinitions, tc.text))
  if err==nil || !strings.Contains(err.Error(),"unexpected token") || !strings.HasSuffix(err.Error(),"\n"+tc.line) {t.Fatalf("expected source line %q in error: %v",tc.line,err)}
 }
}
`)
}

func TestGeneratedReaderInterface(t *testing.T) {
	runGeneratedTests(t, "main:\n  main:NUM\n", `package example
import ("errors"; "io"; "strings"; "testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
type tokenReader struct { token *tokens.Token; err error }
func (r *tokenReader) Next() (*tokens.Token,error) {
 if r.token!=nil {token:=r.token;r.token=nil;return token,nil}
 if r.err!=nil {return nil,r.err}
 return nil,io.EOF
}
func TestReaderInterface(t *testing.T) {
 var reader tokens.Reader=&tokenReader{token:&tokens.Token{Name:"NUM",Val:"42"}}
 tree,err:=Parse(reader)
 if err!=nil || tree.Main.NUM!="42" {t.Fatalf("custom reader: %v %v",tree,err)}
 _,err=Parse(&tokenReader{token:&tokens.Token{Name:"PLUS",Val:"+",Offset:237}})
 if err==nil || !strings.Contains(err.Error(),"unexpected token 1 (\"+\") at byte offset 237;") {t.Fatalf("syntax error: %v",err)}
 failure:=errors.New("reader failed")
 _,err=Parse(&tokenReader{err:failure})
 if !errors.Is(err,failure) {t.Fatalf("reader error: %v",err)}
}
`)
}

func TestGeneratedBuckets(t *testing.T) {
	runGeneratedTests(t, `main:
  main:definition+ SEMI use+ other?
definition:
  name:IDEN:1
use:
  name:#1
other:
  pair:PLUS IDEN:2 #2
`, `package example
import ("testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestBuckets(t *testing.T) {
 tree,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Bar; Bar Foo Bar + Baz Baz"))
 if err!=nil {t.Fatal(err)}
 if tree.Main.Definition[0].Name.IDEN!="Foo" || tree.Main.Use[0].Name.Bucket1!="Bar" || tree.Main.Use[2].Name.Bucket1!="Bar" || tree.Main.Other.Pair.Bucket2!="Baz" {t.Fatalf("wrong AST: %#v",tree)}

 for _,text:=range []string{"Foo; Bar", "Bar; Foo", "Foo; Foo + Bar Foo"} {
  if tree,err:=Parse(tokens.NewReader(TokenDefinitions,text));err==nil || tree!=nil {t.Fatalf("accepted %q",text)}
 }
}
`)
}

func TestGeneratedBucketAlternatives(t *testing.T) {
	runGeneratedTests(t, `main:
  empty-cache:IDEN use PLUS
  populated-cache:capture use MINUS
  no-capture:IDEN use
  accepted:capture use
capture:
  name:IDEN:1
use:
  name:#1
`, `package example
import ("testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestAlternatives(t *testing.T) {
 tree,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Foo"))
 if err!=nil {t.Fatal(err)}
 if tree.Type!=MainTypeAccepted || tree.Accepted.Use.Name.Bucket1!="Foo" {t.Fatalf("wrong pathway: %#v",tree)}
}
`)
}

func TestGeneratedOptionalBucketIsolation(t *testing.T) {
	runGeneratedTests(t, `main:
  main:capture? IDEN #1
capture:
  name:IDEN:1
`, `package example
import ("testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestOptionalIsolation(t *testing.T) {
 if _,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Foo"));err==nil {t.Fatal("optional capture leaked into skipped path")}
 if _,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Foo Foo"));err!=nil {t.Fatal(err)}
}
`)
}

func TestGeneratedBucketValuesAndRepetition(t *testing.T) {
	runGeneratedTests(t, `main:
  main:IDEN:0* SEMI #0*
`, `package example
import ("io"; "testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
type stream struct {tokens []*tokens.Token}
func(s *stream) Next() (*tokens.Token,error) {
 if len(s.tokens)==0 {return nil,io.EOF}

 token:=s.tokens[0]
 s.tokens=s.tokens[1:]
 return token,nil
}
func TestValues(t *testing.T) {
 tree,err:=Parse(&stream{tokens:[]*tokens.Token{{Name:"IDEN",Val:"same"},{Name:"SEMI",Val:";"},{Name:"NUM",Val:"same"}}})
 if err!=nil || len(tree.Main.Bucket0)!=1 || tree.Main.Bucket0[0]!="same" {t.Fatalf("membership must compare values: %v %v",tree,err)}
}
`)
	runGeneratedTests(t, `main:
  main:IDEN:1* IDEN #1
`, `package example
import ("testing"; "github.com/carlmango11/gccarl/gccarl/tokens")
func TestRepetitionIsolation(t *testing.T) {
 if _,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Bar Bar"));err==nil {t.Fatal("longer repetition leaked Bar into shorter prefix")}

 tree,err:=Parse(tokens.NewReader(TokenDefinitions,"Foo Bar Foo"))
 if err!=nil || len(tree.Main.IDEN0)!=1 || tree.Main.IDEN1!="Bar" || tree.Main.Bucket1!="Foo" {t.Fatalf("repetition backtracking: %v %v",tree,err)}
}
`)
}
