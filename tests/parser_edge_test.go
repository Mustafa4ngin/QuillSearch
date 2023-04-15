package tests

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
	"github.com/Mustafa4ngin/QuillSearch/pkg/query"
)

func TestEdge_EmptyQuery(t *testing.T) {
	p := query.NewParser("body")
	_, err := p.Parse("")
	if err == nil {
		t.Error("expected error for empty query")
	}
}

func TestEdge_WhitespaceOnly(t *testing.T) {
	p := query.NewParser("body")
	_, err := p.Parse("   ")
	if err == nil {
		t.Error("expected error for whitespace-only query")
	}
}

func TestEdge_SingleCharacterTerm(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("a")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeTerm {
		t.Errorf("expected TERM, got %s", node.Type)
	}
}

func TestEdge_UnterminatedQuote(t *testing.T) {
	p := query.NewParser("body")
	_, err := p.Parse(`"unterminated`)
	if err == nil {
		t.Error("expected error for unterminated quote")
	}
}

func TestEdge_EmptyPhrase(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse(`""`)
	if err != nil {
		t.Fatal(err)
	}
	// Empty phrase should parse but return no results
	if node.Type != query.NodePhrase {
		t.Errorf("expected PHRASE, got %s", node.Type)
	}
}

func TestEdge_NestedParentheses(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("((a AND b) OR (c AND d))")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeBoolOr {
		t.Errorf("expected OR at top level, got %s", node.Type)
	}
}

func TestEdge_DeeplyNested(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("(((a)))")
	if err != nil {
		t.Fatal(err)
	}
	// Should unwrap to just term "a"
	if node == nil {
		t.Fatal("expected non-nil node")
	}
}

func TestEdge_MismatchedParen(t *testing.T) {
	p := query.NewParser("body")
	_, err := p.Parse("(a AND b")
	if err == nil {
		t.Error("expected error for mismatched parenthesis")
	}
}

func TestEdge_MultipleOperators(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("a AND b AND c AND d")
	if err != nil {
		t.Fatal(err)
	}
	terms := node.CollectTerms()
	if len(terms) != 4 {
		t.Errorf("expected 4 terms, got %d", len(terms))
	}
}

func TestEdge_MixedBooleans(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("a AND b OR c AND d")
	if err != nil {
		t.Fatal(err)
	}
	if node == nil {
		t.Fatal("expected non-nil node")
	}
	// OR has lower precedence than AND
	if node.Type != query.NodeBoolOr {
		t.Errorf("expected OR at top level, got %s", node.Type)
	}
}

func TestEdge_UnicodeTerms(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	// Index documents with unicode content
	e.Index("u1", map[string]string{"body": "café résumé naïve"})
	e.Index("u2", map[string]string{"body": "über straße münchen"})

	// These should index without errors
	if e.DocCount() != 2 {
		t.Errorf("expected 2 docs, got %d", e.DocCount())
	}
}

func TestEdge_HyphenatedTerms(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("full-text")
	if err != nil {
		t.Fatal(err)
	}
	if node == nil {
		t.Fatal("expected non-nil node")
	}
}

func TestEdge_NumberTerms(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("12345")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeTerm {
		t.Errorf("expected TERM for number, got %s", node.Type)
	}
}

func TestEdge_FieldWithPhrase(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse(`title:"hello world"`)
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeField {
		t.Errorf("expected FIELD, got %s", node.Type)
	}
	if node.Field != "title" {
		t.Errorf("expected field 'title', got %q", node.Field)
	}
}

func TestEdge_NOTWithParens(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("NOT (a OR b)")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeBoolNot {
		t.Errorf("expected NOT, got %s", node.Type)
	}
}

func TestEdge_BoostOnPhrase(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse(`"hello world"^2.5`)
	if err != nil {
		t.Fatal(err)
	}
	if node.Boost != 2.5 {
		t.Errorf("expected boost 2.5, got %f", node.Boost)
	}
}

func TestEdge_WildcardAlone(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("*")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeMatchAll {
		t.Errorf("expected MATCH_ALL, got %s", node.Type)
	}
}

func TestEdge_FuzzyWithAND(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("serch~1 AND engne~1")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeBoolAnd {
		t.Errorf("expected AND, got %s", node.Type)
	}
	if len(node.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(node.Children))
	}
}

func TestEdge_ComplexQueryExecution(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	e.Index("d1", map[string]string{"body": "the quick brown fox"})
	e.Index("d2", map[string]string{"body": "the lazy brown dog"})
	e.Index("d3", map[string]string{"body": "a fast red car"})

	// Complex query: (quick OR lazy) AND brown NOT car
	results, err := e.Search("(quick OR lazy) AND brown", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 2 {
		t.Errorf("expected 2 results, got %d", len(results.Hits))
	}
}

func TestEdge_RangeQueryEdge(t *testing.T) {
	p := query.NewParser("body")
	node, err := p.Parse("price:[0 TO 0]")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != query.NodeRange {
		t.Errorf("expected RANGE, got %s", node.Type)
	}
	if node.Min != 0 || node.Max != 0 {
		t.Errorf("expected [0,0] range")
	}
}

func TestEdge_NodeString(t *testing.T) {
	node := query.NewAndNode(
		query.NewTermNode("hello"),
		query.NewOrNode(query.NewTermNode("world"), query.NewPhraseNode("foo bar")),
	)
	str := node.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}