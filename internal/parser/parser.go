package parser

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/goropikari/rbcomment/internal/model"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_ruby "github.com/tree-sitter/tree-sitter-ruby/bindings/go"
)

type Options struct {
	Path         string
	Mode         string
	Tags         []string
	ContextLines int
	Exclude      []string
	Strict       bool
}

type Parser struct{}

type syntaxNode struct{ node *tree_sitter.Node }

//nolint:cyclop // The extraction pipeline intentionally keeps filtering decisions together.
func (Parser) Parse(source []byte, opt Options) ([]model.Comment, error) {
	p := tree_sitter.NewParser()
	defer p.Close()

	if err := p.SetLanguage(tree_sitter.NewLanguage(tree_sitter_ruby.Language())); err != nil {
		return nil, err
	}

	tree := p.Parse(source, nil)
	defer tree.Close()

	root := tree.RootNode()
	if root.HasError() && opt.Strict {
		return nil, fmt.Errorf("parse error in %s", opt.Path)
	}

	var (
		comments     []*tree_sitter.Node
		declarations []syntaxNode
	)
	collect(root, &comments, &declarations)
	sort.Slice(comments, func(i, j int) bool { return comments[i].StartByte() < comments[j].StartByte() })
	blocks := groupComments(comments, source)
	lines := strings.Split(string(source), "\n")

	result := make([]model.Comment, 0, len(blocks))
	for _, block := range blocks {
		start := int(block[0].StartPosition().Row) + 1
		end := int(block[len(block)-1].EndPosition().Row) + 1
		text := commentText(block, source)

		isDoc, name, kind := associate(end, declarations, source)
		if opt.Mode == "doc" && !isDoc {
			continue
		}

		tags := findTags(text, opt.Tags)
		if tags == nil {
			tags = []string{}
		}

		if opt.Mode == "tagged" && len(tags) == 0 {
			continue
		}

		if excluded(text, opt.Exclude) {
			continue
		}

		context, contextStart, contextEnd := codeContext(lines, block, opt.ContextLines)
		record := model.Comment{Path: opt.Path, Text: text, CommentStart: start, CommentEnd: end, CodeContext: context, CodeStart: contextStart, CodeEnd: contextEnd, IsDoc: isDoc, Tags: tags, SymbolName: name, SymbolKind: kind, TotalFileLines: len(lines)}
		result = append(result, record)
	}

	return result, nil
}

func collect(node *tree_sitter.Node, comments *[]*tree_sitter.Node, declarations *[]syntaxNode) {
	if node.Kind() == "comment" {
		*comments = append(*comments, node)
		return
	}

	if declarationKind(node.Kind()) {
		*declarations = append(*declarations, syntaxNode{node: node})
	}

	for i := uint(0); i < node.ChildCount(); i++ {
		collect(node.Child(i), comments, declarations)
	}
}

func declarationKind(kind string) bool {
	switch kind {
	case "class", "module", "method", "singleton_method", "assignment", "class_variable", "instance_variable":
		return true
	}

	return false
}

func groupComments(nodes []*tree_sitter.Node, source []byte) [][]*tree_sitter.Node {
	var blocks [][]*tree_sitter.Node
	for _, n := range nodes {
		if len(blocks) == 0 {
			blocks = append(blocks, []*tree_sitter.Node{n})
			continue
		}

		last := blocks[len(blocks)-1][len(blocks[len(blocks)-1])-1]
		consecutiveLines := int(n.StartPosition().Row) == int(last.EndPosition().Row)+1

		lineComments := standaloneComment(n, source) && standaloneComment(last, source)
		if consecutiveLines && lineComments {
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], n)
		} else {
			blocks = append(blocks, []*tree_sitter.Node{n})
		}
	}

	return blocks
}

func standaloneComment(node *tree_sitter.Node, source []byte) bool {
	row := int(node.StartPosition().Row)
	column := int(node.StartPosition().Column)

	lines := strings.Split(string(source), "\n")
	if row < 0 || row >= len(lines) || column > len(lines[row]) {
		return false
	}

	return strings.TrimSpace(lines[row][:column]) == ""
}

func commentText(block []*tree_sitter.Node, source []byte) string {
	var parts []string

	for _, n := range block {
		text := n.Utf8Text(source)
		text = strings.TrimSpace(strings.TrimPrefix(text, "#"))
		text = strings.TrimSpace(strings.TrimPrefix(text, "=begin"))

		text = strings.TrimSpace(strings.TrimSuffix(text, "=end"))
		if text != "" {
			parts = append(parts, text)
		}
	}

	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func associate(end int, declarations []syntaxNode, source []byte) (bool, *string, *string) {
	for _, item := range declarations {
		start := int(item.node.StartPosition().Row) + 1
		if start != end+1 {
			continue
		}

		kind := item.node.Kind()

		nameNode := item.node.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}

		name := nameNode.Utf8Text(source)

		return true, &name, &kind
	}

	return false, nil, nil
}

var tagPattern = regexp.MustCompile(`(?i)\b(TODO|FIXME|NOTE)\b`)

func findTags(text string, configured []string) []string {
	var result []string

	for _, configuredTag := range configured {
		if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(configuredTag) + `\b`).MatchString(text) {
			result = append(result, configuredTag)
		}
	}

	if len(configured) == 0 {
		for _, match := range tagPattern.FindAllString(text, -1) {
			result = append(result, strings.ToUpper(match))
		}
	}

	return result
}

func excluded(text string, values []string) bool {
	normalized := strings.ToLower(strings.TrimSpace(text))
	for _, value := range values {
		if normalized == strings.ToLower(strings.TrimSpace(value)) {
			return true
		}
	}

	return false
}

//nolint:cyclop // Inline and block comments have intentionally different context rules.
func codeContext(lines []string, block []*tree_sitter.Node, count int) (string, int, int) {
	firstRow := int(block[0].StartPosition().Row)
	column := int(block[0].StartPosition().Column)

	prefix := ""
	if firstRow >= 0 && firstRow < len(lines) && column <= len(lines[firstRow]) {
		prefix = lines[firstRow][:column]
	}

	inline := block[0].StartPosition().Row == block[0].EndPosition().Row && strings.TrimSpace(prefix) != ""

	start := int(block[len(block)-1].EndPosition().Row) + 2
	if inline {
		start = int(block[0].StartPosition().Row) + 1
	}

	if start < 1 {
		start = 1
	}

	end := start + count - 1
	if inline {
		end = start + count
	}

	if end > len(lines) {
		end = len(lines)
	}

	if end < start {
		return "", start, start - 1
	}

	selected := append([]string(nil), lines[start-1:end]...)
	if inline {
		if column < len(selected[0]) {
			selected[0] = selected[0][:column]
		}
	}

	return strings.Join(selected, "\n"), start, end
}
