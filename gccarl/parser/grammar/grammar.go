package grammar

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/carlmango11/gccarl/gccarl/tokens"
)

type RuleName string
type OptionName string
type Identifier string

// BucketID is a canonical nonnegative decimal bucket number.
type BucketID string

type Cardinality int

const (
	CardSingle Cardinality = iota
	CardZeroOrOne
	CardMultiple
	CardOneOrMore // TODO
)

func (c Cardinality) String() string {
	switch c {
	case CardZeroOrOne:
		return "?"
	case CardMultiple:
		return "*"
	case CardOneOrMore:
		return "+"
	default:
		return ""
	}
}

type Part struct {
	CaptureBucket BucketID
	MatchBucket   BucketID
	Cardinality   Cardinality
	Token         tokens.Name
	Rule          RuleName
}

func (t Part) IsRule() bool {
	return t.Rule != ""
}

type Option struct {
	Name  OptionName
	Parts []*Part
}

type Rule struct {
	Options []*Option
}

var tabChars = map[string]bool{
	" ":  true,
	"\t": true,
}

func Parse(input io.Reader) (map[RuleName]*Rule, error) {
	sc := bufio.NewScanner(input)

	rules := map[RuleName]*Rule{}
	var ruleName RuleName

	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		if tabChars[line[0:1]] {
			if rules[ruleName] == nil {
				return nil, fmt.Errorf("option before rule: %s", line)
			}
			line = strings.TrimSpace(line)
			bits := strings.SplitN(line, ":", 2)

			if len(bits) != 2 {
				return nil, fmt.Errorf("invalid syntax: %s", line)
			}

			label := strings.TrimSpace(bits[0])
			if label == "" {
				return nil, fmt.Errorf("empty option name in rule %q", ruleName)
			}
			tokenStrs := strings.Fields(bits[1])

			if len(tokenStrs) == 1 && tokenStrs[0] == "" {
				tokenStrs = nil
			}

			tokens := make([]*Part, len(tokenStrs))
			for i, tokenStr := range tokenStrs {
				part, err := parseToken(tokenStr)
				if err != nil {
					return nil, fmt.Errorf("rule %q, option %q: %w", ruleName, label, err)
				}

				tokens[i] = part
			}

			option := &Option{
				Name:  OptionName(label),
				Parts: tokens,
			}

			rules[ruleName].Options = append(rules[ruleName].Options, option)
		} else {
			line = strings.TrimSpace(line)
			if !strings.HasSuffix(line, ":") || len(line) == 1 {
				return nil, fmt.Errorf("invalid rule: %s", line)
			}
			ruleName = RuleName(line[:len(line)-1])
			rules[ruleName] = &Rule{}
		}
	}

	if err := sc.Err(); err != nil {
		return nil, err
	}
	err := validate(rules)
	if err != nil {
		return nil, err
	}

	return rules, nil
}

func validate(rules map[RuleName]*Rule) error {
	if len(rules) == 0 {
		return fmt.Errorf("empty grammar")
	}
	for ruleName, rule := range rules {
		if len(rule.Options) == 0 {
			return fmt.Errorf("no options for rule %q", ruleName)
		}

		for _, option := range rule.Options {
			if len(option.Parts) == 0 {
				return fmt.Errorf("no tokens for rule %q, option %q", ruleName, option.Name)
			}

			for _, token := range option.Parts {
				if !token.IsRule() {
					continue
				}

				_, ok := rules[token.Rule]
				if !ok {
					return fmt.Errorf("rule %q not found", token.Rule)
				}
			}
		}
	}

	return nil
}

func parseToken(s string) (*Part, error) {
	var card Cardinality

	if strings.HasSuffix(s, "*") {
		card = CardMultiple
		s = s[:len(s)-1]
	} else if strings.HasSuffix(s, "?") {
		card = CardZeroOrOne
		s = s[:len(s)-1]
	} else if strings.HasSuffix(s, "+") {
		card = CardOneOrMore
		s = s[:len(s)-1]
	}

	t := &Part{
		Cardinality: card,
	}

	if strings.HasPrefix(s, "#") {
		bucket, err := parseBucketID(s[1:])
		if err != nil {
			return nil, err
		}

		t.MatchBucket = bucket
		return t, nil
	}

	if token, bucket, ok := strings.Cut(s, ":"); ok {
		if token == "" || strings.ToUpper(token) != token {
			return nil, fmt.Errorf("bucket capture requires a token: %q", s)
		}

		id, err := parseBucketID(bucket)
		if err != nil {
			return nil, err
		}

		t.Token = tokens.Name(token)
		t.CaptureBucket = id
		return t, nil
	}

	if strings.ToUpper(s) == s {
		t.Token = tokens.Name(s)
	} else {
		t.Rule = RuleName(s)
	}

	return t, nil
}

func parseBucketID(s string) (BucketID, error) {
	if s == "" {
		return "", fmt.Errorf("empty bucket number")
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("invalid bucket number %q", s)
		}
	}

	id := strings.TrimLeft(s, "0")
	if id == "" {
		id = "0"
	}

	return BucketID(id), nil
}
