package grammar

import (
	"strings"
	"testing"
)

func TestMalformedGrammar(t *testing.T) {
	for _, text := range []string{"  a:NUM", "main\n a:NUM", "main:\n a", "main:\n a:", ""} {
		t.Run(text, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(text)); err == nil {
				t.Fatal("accepted malformed grammar")
			}
		})
	}
}

func TestPartCardinality(t *testing.T) {
	rules, err := Parse(strings.NewReader("main:\n  main: NUM+   IDEN?\tPLUS*"))
	if err != nil {
		t.Fatal(err)
	}
	parts := rules["main"].Options[0].Parts
	if len(parts) != 3 || parts[0].Cardinality != CardOneOrMore || parts[1].Cardinality != CardZeroOrOne || parts[2].Cardinality != CardMultiple {
		t.Fatalf("wrong parts: %#v", parts)
	}
}

func TestBucketSyntax(t *testing.T) {
	rules, err := Parse(strings.NewReader("main:\n main:IDEN:000+ #00? IDEN:12 #12*"))
	if err != nil {
		t.Fatal(err)
	}

	parts := rules["main"].Options[0].Parts
	if len(parts) != 4 || parts[0].Token != "IDEN" || parts[0].CaptureBucket != "0" || parts[0].Cardinality != CardOneOrMore || parts[1].MatchBucket != "0" || parts[1].Cardinality != CardZeroOrOne || parts[2].CaptureBucket != "12" || parts[3].MatchBucket != "12" {
		t.Fatalf("wrong parts: %#v", parts)
	}
}

func TestInvalidBucketSyntax(t *testing.T) {
	for _, part := range []string{"IDEN:", "IDEN:-1", "IDEN:x", "IDEN:1:2", "#", "#-1", "#x", "#:1", "#1:2", "rule:1"} {
		t.Run(part, func(t *testing.T) {
			if _, err := Parse(strings.NewReader("main:\n main:" + part)); err == nil {
				t.Fatal("accepted invalid bucket syntax")
			}
		})
	}
}
