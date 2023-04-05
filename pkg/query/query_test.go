package query

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func makeTestIdx() *index.InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())
	idx := index.NewInvertedIndex(fa)

	docs := []struct {
		id   string
		body string
	}{
		{"doc1", "the quick brown fox jumps over the lazy dog"},
		{"doc2", "the quick brown cat sits on the mat"},
		{"doc3", "search engine indexing is fast and efficient"},
		{"doc4", "full text search with inverted index"},
		{"doc5", "lazy dogs sleep all day"},
	}

	for _, d := range docs {
		doc := document.NewDocument(d.id)
		doc.AddField(document.NewTextField("body", d.body))
		idx.IndexDocument(doc)
	}

	return idx
}

func TestParser_SimpleTerm(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hello")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeTerm {
		t.Errorf("expected TERM node, got %s", node.Type)
	}
	if node.Term != "hello" {
		t.Errorf("expected 'hello', got %q", node.Term)
	}
}

func TestParser_Phrase(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse(`"hello world"`)
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodePhrase {
		t.Errorf("expected PHRASE node, got %s", node.Type)
	}
	if node.Term != "hello world" {
		t.Errorf("expected 'hello world', got %q", node.Term)
	}
}

func TestParser_AND(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hello AND world")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolAnd {
		t.Errorf("expected AND node, got %s", node.Type)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}
}

func TestParser_OR(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hello OR world")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolOr {
		t.Errorf("expected OR node, got %s", node.Type)
	}
}

func TestParser_NOT(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("NOT hello")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolNot {
		t.Errorf("expected NOT node, got %s", node.Type)
	}
}

func TestParser_FieldScoped(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("title:hello")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeField {
		t.Errorf("expected FIELD node, got %s", node.Type)
	}
	if node.Field != "title" {
		t.Errorf("expected field 'title', got %q", node.Field)
	}
}

func TestParser_Parentheses(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("(hello OR world) AND test")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolAnd {
		t.Errorf("expected AND node, got %s", node.Type)
	}
}

func TestParser_Boost(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hello^2.5")
	if err != nil {
		t.Fatal(err)
	}
	if node.Boost != 2.5 {
		t.Errorf("expected boost 2.5, got %f", node.Boost)
	}
}

func TestParser_Wildcard(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hel*")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeWildcard {
		t.Errorf("expected WILDCARD node, got %s", node.Type)
	}
}

func TestParser_MatchAll(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("*")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeMatchAll {
		t.Errorf("expected MATCH_ALL, got %s", node.Type)
	}
}

func TestParser_Empty(t *testing.T) {
	p := NewParser("body")
	_, err := p.Parse("")
	if err == nil {
		t.Fatal("expected error for empty query")
	}
}

func TestParser_UnterminatedQuote(t *testing.T) {
	p := NewParser("body")
	_, err := p.Parse(`"unterminated`)
	if err == nil {
		t.Fatal("expected error for unterminated quote")
	}
}

func TestParser_ImplicitAND(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("hello world")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolAnd {
		t.Errorf("expected implicit AND, got %s", node.Type)
	}
}

func TestParser_ComplexQuery(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse(`title:"search engine" AND (fast OR efficient) NOT slow`)
	if err != nil {
		t.Fatal(err)
	}
	if node == nil {
		t.Fatal("expected non-nil node")
	}
}

func TestExecutor_SimpleTerm(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("quick")
	results := exec.Execute(node)

	if len(results) != 2 {
		t.Fatalf("expected 2 results for 'quick', got %d", len(results))
	}
}

func TestExecutor_AND(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("quick AND fox")
	results := exec.Execute(node)

	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'quick AND fox', got %d", len(results))
	}
}

func TestExecutor_OR(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("fox OR cat")
	results := exec.Execute(node)

	if len(results) != 2 {
		t.Fatalf("expected 2 results for 'fox OR cat', got %d", len(results))
	}
}

func TestExecutor_NOT(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("NOT quick")
	results := exec.Execute(node)

	if len(results) < 2 {
		t.Fatalf("expected at least 2 results for NOT quick, got %d", len(results))
	}
}

func TestExecutor_Phrase(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse(`"quick brown fox"`)
	results := exec.Execute(node)

	if len(results) != 1 {
		t.Fatalf("expected 1 result for phrase 'quick brown fox', got %d", len(results))
	}
}

func TestExecutor_NoResults(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("nonexistentterm")
	results := exec.Execute(node)

	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestExecutor_Wildcard(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	node, _ := p.Parse("sear*")
	results := exec.Execute(node)

	if len(results) < 1 {
		t.Fatalf("expected at least 1 result for wildcard 'sear*', got %d", len(results))
	}
}

func TestExecutor_TermBoost(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")
	p := NewParser("body")

	// "quick^3.0" should boost quick's score
	node, err := p.Parse("quick^3.0")
	if err != nil {
		t.Fatal(err)
	}
	results := exec.Execute(node)
	if len(results) == 0 {
		t.Fatal("expected results")
	}

	// Compare with unboosted
	nodeUnboosted, _ := p.Parse("quick")
	unboosted := exec.Execute(nodeUnboosted)

	if len(results) != len(unboosted) {
		t.Fatal("boost should not change result count")
	}

	// Boosted score should be higher
	if results[0].Score <= unboosted[0].Score {
		t.Errorf("boosted score %f should be > unboosted %f", results[0].Score, unboosted[0].Score)
	}
}

func TestExecuteWeighted_OR(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")

	// Build: fox^2.0 OR cat^1.0
	foxNode := NewTermNode("fox")
	foxNode.Boost = 2.0
	catNode := NewTermNode("cat")
	catNode.Boost = 1.0
	orNode := NewOrNode(foxNode, catNode)

	results := exec.ExecuteWeighted(orNode)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// Find fox result - should have higher boost effect
	var foxScore, catScore float64
	for _, r := range results {
		// doc 0 = fox doc, doc 1 = cat doc
		if r.DocID == 0 {
			foxScore = r.Score
		} else if r.DocID == 1 {
			catScore = r.Score
		}
	}
	if foxScore <= catScore {
		t.Errorf("fox (boost=2) score %f should be > cat (boost=1) score %f", foxScore, catScore)
	}
}

func TestExecuteWeighted_AND(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")

	// quick^2.0 AND fox^1.0
	quickNode := NewTermNode("quick")
	quickNode.Boost = 2.0
	foxNode := NewTermNode("fox")
	foxNode.Boost = 1.0

	andNode := NewAndNode(quickNode, foxNode)
	results := exec.ExecuteWeighted(andNode)

	if len(results) != 1 {
		t.Fatalf("expected 1 result for quick AND fox, got %d", len(results))
	}
	// Score should combine both boosted scores
	if results[0].Score <= 0 {
		t.Error("expected positive combined score")
	}
}

func TestExecuteWeighted_FieldScoped(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")

	termNode := NewTermNode("quick")
	termNode.Boost = 3.0
	fieldNode := NewFieldNode("body", termNode)

	results := exec.ExecuteWeighted(fieldNode)
	if len(results) < 1 {
		t.Fatal("expected results")
	}
}

func TestOptimizer_FlattenNestedAND(t *testing.T) {
	node := NewAndNode(
		NewAndNode(NewTermNode("a"), NewTermNode("b")),
		NewTermNode("c"),
	)
	optimized := Optimize(node)

	if optimized.Type != NodeBoolAnd {
		t.Fatalf("expected AND, got %s", optimized.Type)
	}
	if len(optimized.Children) != 3 {
		t.Errorf("expected 3 children after flatten, got %d", len(optimized.Children))
	}
}

func TestOptimizer_EliminateDuplicates(t *testing.T) {
	node := NewAndNode(
		NewTermNode("hello"),
		NewTermNode("hello"),
		NewTermNode("world"),
	)
	optimized := Optimize(node)

	if len(optimized.Children) != 2 {
		t.Errorf("expected 2 children after dedup, got %d", len(optimized.Children))
	}
}

func TestOptimizer_SingleChildUnwrap(t *testing.T) {
	node := NewAndNode(NewTermNode("hello"))
	optimized := Optimize(node)

	if optimized.Type != NodeTerm {
		t.Errorf("expected single AND child to unwrap to TERM, got %s", optimized.Type)
	}
}

func TestOptimizer_DoubleNegation(t *testing.T) {
	node := NewNotNode(NewNotNode(NewTermNode("hello")))
	optimized := Optimize(node)

	if optimized.Type != NodeTerm {
		t.Errorf("expected double NOT to unwrap, got %s", optimized.Type)
	}
}

func TestNode_CollectTerms(t *testing.T) {
	node := NewAndNode(
		NewTermNode("hello"),
		NewOrNode(NewTermNode("world"), NewPhraseNode("foo bar")),
	)
	terms := node.CollectTerms()
	if len(terms) != 4 {
		t.Errorf("expected 4 terms, got %d: %v", len(terms), terms)
	}
}

func TestParser_RangeQuery(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("price:[10 TO 100]")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeRange {
		t.Errorf("expected RANGE node, got %s", node.Type)
	}
	if node.Field != "price" {
		t.Errorf("expected field 'price', got %q", node.Field)
	}
	if node.Min != 10 || node.Max != 100 {
		t.Errorf("expected range [10, 100], got [%f, %f]", node.Min, node.Max)
	}
}

func TestParser_RangeQuery_Float(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("score:[1.5 TO 9.9]")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeRange {
		t.Errorf("expected RANGE node, got %s", node.Type)
	}
	if node.Min != 1.5 || node.Max != 9.9 {
		t.Errorf("expected range [1.5, 9.9], got [%f, %f]", node.Min, node.Max)
	}
}

func TestParser_RangeAndTerm(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("price:[10 TO 50] AND search")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeBoolAnd {
		t.Errorf("expected AND node, got %s", node.Type)
	}
}

func makeRangeTestIdx() *index.InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.KeywordAnalyzer())
	idx := index.NewInvertedIndex(fa)

	prices := []struct {
		id    string
		price string
		body  string
	}{
		{"p1", "10", "cheap widget"},
		{"p2", "25", "medium widget"},
		{"p3", "50", "premium widget"},
		{"p4", "100", "luxury widget"},
		{"p5", "200", "ultra widget"},
	}

	for _, p := range prices {
		doc := document.NewDocument(p.id)
		doc.AddField(document.NewTextField("price", p.price))
		doc.AddField(document.NewTextField("body", p.body))
		idx.IndexDocument(doc)
	}
	return idx
}

func TestExecutor_Range(t *testing.T) {
	idx := makeRangeTestIdx()
	exec := NewExecutor(idx, "body")

	node := NewRangeNode("price", 10, 50, true, true)
	results := exec.Execute(node)
	if len(results) != 3 {
		t.Fatalf("expected 3 results for price:[10 TO 50], got %d", len(results))
	}
}

func TestExecutor_Range_Exclusive(t *testing.T) {
	idx := makeRangeTestIdx()
	exec := NewExecutor(idx, "body")

	node := NewRangeNode("price", 10, 50, false, false)
	results := exec.Execute(node)
	// Only 25 matches (exclusive of both 10 and 50)
	if len(results) != 1 {
		t.Fatalf("expected 1 result for price:(10 TO 50), got %d", len(results))
	}
}

func TestExecutor_Range_NoResults(t *testing.T) {
	idx := makeRangeTestIdx()
	exec := NewExecutor(idx, "body")

	node := NewRangeNode("price", 500, 1000, true, true)
	results := exec.Execute(node)
	if len(results) != 0 {
		t.Fatalf("expected 0 results for price:[500 TO 1000], got %d", len(results))
	}
}

func TestParser_FuzzyDefault(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("serch~1")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeFuzzy {
		t.Errorf("expected FUZZY node, got %s", node.Type)
	}
	if node.Term != "serch" {
		t.Errorf("expected term 'serch', got %q", node.Term)
	}
	if node.MaxEdits != 1 {
		t.Errorf("expected MaxEdits 1, got %d", node.MaxEdits)
	}
}

func TestParser_FuzzyWithDistance(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("helo~2")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeFuzzy {
		t.Errorf("expected FUZZY node, got %s", node.Type)
	}
	if node.MaxEdits != 2 {
		t.Errorf("expected MaxEdits 2, got %d", node.MaxEdits)
	}
}

func TestParser_FuzzyWithNoDistance(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("serch~ AND other")
	if err != nil {
		t.Fatal(err)
	}
	// Should parse as AND with fuzzy (default edit 1) and term
	if node.Type != NodeBoolAnd {
		t.Errorf("expected AND node, got %s", node.Type)
	}
}

func TestParser_FuzzyWithBoost(t *testing.T) {
	p := NewParser("body")
	node, err := p.Parse("serch~1")
	if err != nil {
		t.Fatal(err)
	}
	if node.Type != NodeFuzzy {
		t.Errorf("expected FUZZY, got %s", node.Type)
	}
	if node.Boost != 1.0 {
		t.Errorf("expected default boost 1.0, got %f", node.Boost)
	}
}

func TestExecutor_Fuzzy(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")

	// "serch" with edit distance 1 should match "search"
	node := NewFuzzyNode("serch", 1, 0)
	results := exec.Execute(node)
	if len(results) < 1 {
		t.Fatalf("expected at least 1 fuzzy result for 'serch~1', got %d", len(results))
	}
}

func TestExecutor_Fuzzy_NoMatch(t *testing.T) {
	idx := makeTestIdx()
	exec := NewExecutor(idx, "body")

	node := NewFuzzyNode("xyzabc", 1, 0)
	results := exec.Execute(node)
	if len(results) != 0 {
		t.Fatalf("expected 0 results for 'xyzabc~1', got %d", len(results))
	}
}

func TestDamerauLevenshteinDistance(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"a", "", 1},
		{"ca", "abc", 3},
		{"ab", "ba", 1}, // transposition
		{"abcd", "abdc", 1},
	}
	for _, tt := range tests {
		got := DamerauLevenshteinDistance(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("DamerauLevenshteinDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestFuzzyMatch(t *testing.T) {
	if !FuzzyMatch("search", "serch", 1, 0) {
		t.Error("expected match for search/serch with edits=1")
	}
	if FuzzyMatch("search", "xyz", 1, 0) {
		t.Error("expected no match for search/xyz with edits=1")
	}
}

func TestFuzzyMatch_WithPrefix(t *testing.T) {
	if !FuzzyMatch("search", "searc", 1, 3) {
		t.Error("expected match with prefix=3")
	}
	if FuzzyMatch("search", "xearch", 1, 3) {
		t.Error("expected no match when prefix doesn't match")
	}
}

func TestFuzzyTerms(t *testing.T) {
	candidates := []string{"search", "sear", "reach", "beach", "serch"}
	matches := FuzzyTerms("search", candidates, 1, 0)
	if len(matches) < 2 {
		t.Errorf("expected at least 2 fuzzy matches, got %d: %v", len(matches), matches)
	}
}

func TestNewFuzzyNode(t *testing.T) {
	n := NewFuzzyNode("test", 2, 3)
	if n.Type != NodeFuzzy {
		t.Errorf("expected FUZZY, got %s", n.Type)
	}
	if n.Term != "test" || n.MaxEdits != 2 || n.PrefixLength != 3 {
		t.Error("fuzzy node fields incorrect")
	}
}

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"a", "", 1},
		{"", "b", 1},
		{"kitten", "sitting", 3},
		{"saturday", "sunday", 3},
		{"search", "search", 0},
		{"search", "serch", 1},
		{"abc", "abc", 0},
		{"abc", "abd", 1},
		{"abc", "abcd", 1},
	}

	for _, tt := range tests {
		got := LevenshteinDistance(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNewRangeNode(t *testing.T) {
	n := NewRangeNode("age", 18, 65, true, false)
	if n.Type != NodeRange {
		t.Errorf("expected RANGE, got %s", n.Type)
	}
	if n.Field != "age" || n.Min != 18 || n.Max != 65 {
		t.Error("range node fields incorrect")
	}
	if !n.MinInclusive || n.MaxInclusive {
		t.Error("range inclusiveness incorrect")
	}
}

func TestNode_TermCount(t *testing.T) {
	node := NewAndNode(
		NewTermNode("a"),
		NewTermNode("b"),
		NewNotNode(NewTermNode("c")),
	)
	if node.TermCount() != 3 {
		t.Errorf("expected term count 3, got %d", node.TermCount())
	}
}