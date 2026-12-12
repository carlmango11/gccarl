package cparser

import (
	"testing"

	"github.com/carlmango11/gccarl/gccarl/tokens"
)

func TestTypedefBuckets(t *testing.T) {
	for _, text := range []string{
		"typedef int Foo; Foo value;",
		"typedef int Foo; typedef Foo Bar; Bar value;",
		"typedef int *Foo; Foo value;",
		"typedef int Foo[2]; Foo value;",
	} {
		t.Run(text, func(t *testing.T) {
			tree, err := Parse(tokens.NewReader(TokenDefinitions, text))
			if err != nil {
				t.Fatal(err)
			}

			declarations := tree.Main.DecDef
			custom := declarations[len(declarations)-1].Declaration.Declaration.VarDec.VarDec.VarDec.Type.Custom
			if custom == nil || custom.Bucket1 == "" {
				t.Fatal("missing typedef name in AST")
			}
		})
	}

	for _, text := range []string{"Foo value;", "Foo value; typedef int Foo;"} {
		if _, err := Parse(tokens.NewReader(TokenDefinitions, text)); err == nil {
			t.Fatalf("accepted unknown type: %s", text)
		}
	}
}
