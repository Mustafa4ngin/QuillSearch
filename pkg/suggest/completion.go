package suggest

import (
	"sort"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
)

// CompletionEngine provides autocomplete functionality using a trie
// backed by analyzed terms from the index. It supports fuzzy matching
// by generating edit-distance-1 variants of the input.
type CompletionEngine struct {
	trie     *Trie
	analyzer *analyzer.Analyzer
}

// NewCompletionEngine creates a completion engine.
func NewCompletionEngine(a *analyzer.Analyzer) *CompletionEngine {
	return &CompletionEngine{
		trie:     NewTrie(),
		analyzer: a,
	}
}

// AddText analyzes text and adds all resulting terms to the trie.
func (ce *CompletionEngine) AddText(text string) {
	tokens := ce.analyzer.Analyze(text)
	for _, tok := range tokens {
		ce.trie.Insert(tok.Term, text)
	}
}

// AddTerm adds a single term directly (no analysis).
func (ce *CompletionEngine) AddTerm(term string, freq int) {
	ce.trie.InsertWithFreq(term, freq)
}

// Complete returns autocomplete suggestions for the given prefix.
func (ce *CompletionEngine) Complete(prefix string, maxResults int) []Suggestion {
	prefix = strings.ToLower(prefix)
	return ce.trie.Suggest(prefix, maxResults)
}

// FuzzyComplete returns suggestions for the prefix plus edit-distance-1
// variants, enabling typo-tolerant autocomplete.
func (ce *CompletionEngine) FuzzyComplete(prefix string, maxResults int) []Suggestion {
	prefix = strings.ToLower(prefix)

	perVariantLimit := maxResults * 2
	if perVariantLimit < 20 {
		perVariantLimit = 20
	}

	seen := make(map[string]Suggestion)
	for _, s := range ce.trie.Suggest(prefix, perVariantLimit) {
		seen[s.Text] = s
	}

	variants := editDistance1(prefix)
	for _, v := range variants {
		for _, s := range ce.trie.Suggest(v, perVariantLimit) {
			if _, ok := seen[s.Text]; !ok {
				s.Score = 0.8
				seen[s.Text] = s
			}
		}
	}

	results := make([]Suggestion, 0, len(seen))
	for _, s := range seen {
		results = append(results, s)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Freq != results[j].Freq {
			return results[i].Freq > results[j].Freq
		}
		return results[i].Text < results[j].Text
	})

	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}

	return results
}

// Size returns the number of terms in the completion engine.
func (ce *CompletionEngine) Size() int {
	return ce.trie.Size()
}

// editDistance1 generates all strings at edit distance 1 from the input.
// This includes deletions, transpositions, replacements, and insertions.
func editDistance1(word string) []string {
	runes := []rune(word)
	n := len(runes)
	if n == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	var results []string

	addUnique := func(s string) {
		if _, ok := seen[s]; !ok && s != word {
			seen[s] = struct{}{}
			results = append(results, s)
		}
	}

	// Deletions
	for i := 0; i < n; i++ {
		variant := string(runes[:i]) + string(runes[i+1:])
		addUnique(variant)
	}

	// Transpositions
	for i := 0; i < n-1; i++ {
		swapped := make([]rune, n)
		copy(swapped, runes)
		swapped[i], swapped[i+1] = swapped[i+1], swapped[i]
		addUnique(string(swapped))
	}

	// Replacements
	for i := 0; i < n; i++ {
		for c := 'a'; c <= 'z'; c++ {
			if c != runes[i] {
				replaced := make([]rune, n)
				copy(replaced, runes)
				replaced[i] = c
				addUnique(string(replaced))
			}
		}
	}

	// Insertions (only at prefix boundary for efficiency)
	for c := 'a'; c <= 'z'; c++ {
		addUnique(string(runes) + string(c))
	}

	return results
}

// ContextualComplete provides suggestions weighted by recent user context.
// It boosts suggestions that match terms in the context text.
func (ce *CompletionEngine) ContextualComplete(prefix string, context string, maxResults int) []Suggestion {
	suggestions := ce.Complete(prefix, 0)

	contextTerms := make(map[string]struct{})
	if context != "" {
		tokens := ce.analyzer.Analyze(context)
		for _, tok := range tokens {
			contextTerms[tok.Term] = struct{}{}
		}
	}

	for i := range suggestions {
		if _, ok := contextTerms[suggestions[i].Text]; ok {
			suggestions[i].Score += 2.0
		}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		si := float64(suggestions[i].Freq) + suggestions[i].Score
		sj := float64(suggestions[j].Freq) + suggestions[j].Score
		return si > sj
	})

	if maxResults > 0 && len(suggestions) > maxResults {
		suggestions = suggestions[:maxResults]
	}

	return suggestions
}