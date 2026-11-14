package parser

import (
	_ "embed"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/carlmango11/gccarl/gccarl/parser/grammar"
	"github.com/carlmango11/gccarl/gccarl/tokens"
)

//go:embed template_go.txt
var typesTemplate string

var debug bool = true

type Generator struct {
	packageName string
	grammar     map[grammar.RuleName]*grammar.Rule
	nodeC       int
	ast         strings.Builder
	types       strings.Builder
	astNodes    strings.Builder
}

func (g *Generator) generate(n *Node, outDir string) error {
	g.generateTypes()
	g.generateAST(n)

	outDir = outDir + "/" + g.packageName + "/"

	err := os.MkdirAll(outDir, 0755)
	if err != nil {
		return err
	}

	typesFile := outDir + "/types.go"
	astFile := outDir + "/ast.go"

	err = g.writeFile(g.types.String(), typesFile)
	if err != nil {
		return err
	}

	err = g.writeFile(g.astNodes.String()+"\n"+g.ast.String(), astFile)
	if err != nil {
		return err
	}

	return nil
}

func (g *Generator) writeFile(output, fileName string) error {
	astF, err := os.Create(fileName)
	if err != nil {
		return err
	}

	defer astF.Close()

	_, err = astF.WriteString(output)
	if err != nil {
		return err
	}

	return nil
}

func (g *Generator) generateAST(n *Node) {
	g.ast.WriteString("package " + g.packageName)
	g.ast.WriteString("\n\nvar MainNode = n0\n")

	g.generateNode(n)
}

func (g *Generator) generateNode(n *Node) {
	n.ID = g.nodeC
	g.nodeC++

	for _, v := range n.Values {
		if v.Node != nil {
			g.generateNode(v.Node)
		}
	}

	g.ast.WriteString(fmt.Sprintf("\nvar n%v = &%v {\n", n.ID, kebabToCamel(string(n.Key.Rule))))
	g.ast.WriteString(fmt.Sprintf("\tType: %s,\n", typeEnumField(n.Key.Rule, n.Key.Option)))
	g.ast.WriteString(fmt.Sprintf("\t%s: &%v{\n", optionField(n.Key.Option), optionStruct(n.Key.Rule, n.Key.Option)))

	g.writeValues(n)

	g.ast.WriteString("\t},\n}\n")
}

type nodeGroups struct {
	singleVal *Value
	vs        []*Value
}

func toGroups(vals []*Value) []*nodeGroups {
	var g []*nodeGroups
	var last *Value

	for _, v := range vals {
		if v.Cardinality == grammar.CardMultiple {
			if last != nil && v.EqualType(last) {
				g[len(g)-1].vs = append(g[len(g)-1].vs, v)
			} else {
				g = append(g, &nodeGroups{vs: []*Value{v}})
			}
		} else {
			g = append(g, &nodeGroups{
				singleVal: v,
			})
		}

		last = v
	}

	return g
}

func (g *Generator) writeValues(n *Node) {
	for _, group := range toGroups(n.Values) {
		if group.singleVal != nil {
			g.writeValue(group.singleVal)
		} else {
			g.writeNValues(group.vs)
		}
	}
}

func (g *Generator) writeNValues(vals []*Value) {
	g.ast.WriteString(fmt.Sprintf("\t\t%s: []%s {\n", vals[0].fieldName(), vals[0].typeName()))

	for _, v := range vals {
		if v.Node != nil {
			g.ast.WriteString(fmt.Sprintf("\t\t\tn%d,\n", v.Node.ID))
		} else {
			g.ast.WriteString(fmt.Sprintf("\t\t\t%q,\n", v.Token.Val))
		}
	}

	g.ast.WriteString("\t\t},\n")
}

func (g *Generator) writeValue(val *Value) {
	if val.Node != nil {
		g.ast.WriteString(fmt.Sprintf("\t\t%v: n%v,\n", val.fieldName(), val.Node.ID))
	} else {
		g.ast.WriteString(fmt.Sprintf("\t\t%v: %q,\n", val.fieldName(), val.Token.Val))
	}
}

func (g *Generator) generateTypes() {
	g.types.WriteString("package " + g.packageName + "\n")
	tks := map[tokens.Name]bool{}
	for _, name := range sortedRules(g.grammar) {
		rule := g.grammar[name]
		g.types.WriteString(g.generateRuleType(name, rule.Options))
		for _, option := range rule.Options {
			g.types.WriteString(generateOptionType(RuleKey{name, option.Name}, option.Parts))
			for _, part := range option.Parts {
				if part.Token != "" {
					tks[part.Token] = true
				}
			}
		}
	}
	g.types.WriteString(generateTokens(tks))
}

func generateOptionTypes(types map[RuleKey][]*grammar.Part) string {
	var sb strings.Builder

	for rk, parts := range types {
		output := generateOptionType(rk, parts)
		sb.WriteString(output)
	}

	sb.WriteString("\n")
	return sb.String()
}

func optionStruct(r grammar.RuleName, o grammar.OptionName) string {
	ruleName := kebabToCamel(string(r))
	optionName := kebabToCamel(string(o))

	return fmt.Sprintf("%s_%sOption", ruleName, optionName)
}

func generateOptionType(rk RuleKey, parts []*grammar.Part) string {
	var sb strings.Builder

	structName := optionStruct(rk.Rule, rk.Option)

	sb.WriteString(fmt.Sprintf("type %s struct {\n", structName))

	fields := partFields(parts)
	for i, part := range parts {
		tag := ""
		if part.IsRule() || part.Cardinality == grammar.CardMultiple || part.Cardinality == grammar.CardOneOrMore {
			tag = " `json:\",omitempty\"`"
		}

		fmt.Fprintf(&sb, "\t%s %s%s\n", fields[i], partType(part), tag)
	}

	sb.WriteString("}\n\n")
	out := sb.String()

	debugf("generated option %q:\n%s", structName, out)

	return out
}

func optionRuleFieldName(r grammar.RuleName) string {
	return kebabToCamel(string(r))
}

func generateTokens(tks map[tokens.Name]bool) string {
	var sb strings.Builder

	names := make([]string, 0, len(tks))
	for tk := range tks {
		names = append(names, string(tk))
	}
	sort.Strings(names)
	for _, tk := range names {
		sb.WriteString(fmt.Sprintf("\ntype %v string", tk))
	}

	return sb.String()
}

func (g *Generator) generateRuleType(rule grammar.RuleName, options []*grammar.Option) string {
	ruleName := kebabToCamel(string(rule))

	text := strings.ReplaceAll(typesTemplate, "{{name}}", ruleName)

	var enums, fields strings.Builder

	for _, o := range options {
		optionName := kebabToCamel(string(o.Name))

		enums.WriteString(fmt.Sprintf("\n\t%s %s = \"%s\"", typeEnumField(rule, o.Name), typeEnumType(rule), o.Name))
		fields.WriteString(fmt.Sprintf("\n\t%s *%s `json:\",omitempty\"`", optionName, optionStruct(rule, o.Name)))
	}

	text = strings.ReplaceAll(text, "{{type-enums}}", enums.String())
	text = strings.ReplaceAll(text, "{{fields}}", fields.String())

	return text
}

func typeEnumField(rule grammar.RuleName, option grammar.OptionName) string {
	return fmt.Sprintf("%sType%s", kebabToCamel(string(rule)), kebabToCamel(string(option)))
}

func typeEnumType(rule grammar.RuleName) string {
	return fmt.Sprintf("%sType", kebabToCamel(string(rule)))
}

func kebabToCamel(s string) string {
	parts := strings.Split(s, "-")

	for i, part := range parts {
		if part == "" {
			continue
		}

		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}

	return strings.Join(parts, "")
}

func optionField(o grammar.OptionName) string {
	return kebabToCamel(string(o))
}
