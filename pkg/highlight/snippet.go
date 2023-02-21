package highlight

import (
	"strings"
	"unicode"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
)

// SnippetConfig controls snippet extraction behavior.
type SnippetConfig struct {
	MaxLength     int
	MaxFragments  int
	Separator     string
	PreTag        string
	PostTag       string
}

// DefaultSnippetConfig returns sensible defaults for snippet extraction.
func DefaultSnippetConfig() SnippetConfig {
	return SnippetConfig{
		MaxLength:    150,
		MaxFragments: 3,
		Separator:    " ... ",
		PreTag:       "<b>",
		PostTag:      "</b>",
	}
}

// SnippetExtractor selects the most relevant passages from text that
// contain query terms, then highlights them.
type SnippetExtractor struct {
	config   SnippetConfig
	analyzer *analyzer.Analyzer
}

// NewSnippetExtractor creates a snippet extractor with the given config.
func NewSnippetExtractor(config SnippetConfig, a *analyzer.Analyzer) *SnippetExtractor {
	return &SnippetExtractor{config: config, analyzer: a}
}

// DefaultSnippetExtractor creates an extractor with default settings.
func DefaultSnippetExtractor() *SnippetExtractor {
	return NewSnippetExtractor(DefaultSnippetConfig(), analyzer.StandardAnalyzer())
}

// Extract returns the best snippet from the text for the given query terms.
func (se *SnippetExtractor) Extract(text string, queryTerms []string) string {
	if text == "" || len(queryTerms) == 0 {
		return truncate(text, se.config.MaxLength)
	}

	termSet := make(map[string]struct{})
	for _, t := range queryTerms {
		termSet[strings.ToLower(t)] = struct{}{}
	}

	sentences := splitSentences(text)
	scored := se.scoreSentences(sentences, termSet)

	fragments := selectBestFragments(scored, se.config.MaxFragments)

	hl := NewHighlighter(se.config.PreTag, se.config.PostTag, se.analyzer)
	var parts []string
	totalLen := 0

	for _, frag := range fragments {
		remaining := se.config.MaxLength - totalLen
		if remaining <= 0 {
			break
		}

		highlighted := hl.Highlight(frag.text, queryTerms)
		if len(highlighted) > remaining {
			highlighted = truncate(highlighted, remaining)
		}

		parts = append(parts, highlighted)
		totalLen += len(frag.text)
	}

	return strings.Join(parts, se.config.Separator)
}

// ExtractMultiple returns multiple separate snippets.
func (se *SnippetExtractor) ExtractMultiple(text string, queryTerms []string) []string {
	if text == "" || len(queryTerms) == 0 {
		return []string{truncate(text, se.config.MaxLength)}
	}

	termSet := make(map[string]struct{})
	for _, t := range queryTerms {
		termSet[strings.ToLower(t)] = struct{}{}
	}

	sentences := splitSentences(text)
	scored := se.scoreSentences(sentences, termSet)
	fragments := selectBestFragments(scored, se.config.MaxFragments)

	hl := NewHighlighter(se.config.PreTag, se.config.PostTag, se.analyzer)
	results := make([]string, 0, len(fragments))
	for _, frag := range fragments {
		results = append(results, hl.Highlight(frag.text, queryTerms))
	}

	return results
}

type scoredSentence struct {
	text     string
	score    float64
	position int
}

func (se *SnippetExtractor) scoreSentences(sentences []string, terms map[string]struct{}) []scoredSentence {
	scored := make([]scoredSentence, len(sentences))

	for i, sent := range sentences {
		tokens := se.analyzer.Analyze(sent)
		score := 0.0
		matchCount := 0
		uniqueMatches := make(map[string]struct{})

		for _, tok := range tokens {
			if _, ok := terms[tok.Term]; ok {
				matchCount++
				uniqueMatches[tok.Term] = struct{}{}
			}
		}

		if len(tokens) > 0 {
			density := float64(matchCount) / float64(len(tokens))
			coverage := float64(len(uniqueMatches)) / float64(len(terms))
			score = density*0.4 + coverage*0.6
		}

		if i == 0 {
			score += 0.1
		}

		scored[i] = scoredSentence{
			text:     sent,
			score:    score,
			position: i,
		}
	}

	return scored
}

func selectBestFragments(scored []scoredSentence, maxFragments int) []scoredSentence {
	if len(scored) == 0 {
		return nil
	}

	type indexedScore struct {
		idx   int
		score float64
	}
	indices := make([]indexedScore, len(scored))
	for i, s := range scored {
		indices[i] = indexedScore{i, s.score}
	}

	for i := 0; i < len(indices)-1; i++ {
		for j := i + 1; j < len(indices); j++ {
			if indices[j].score > indices[i].score {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}

	n := maxFragments
	if n > len(indices) {
		n = len(indices)
	}

	selected := make([]int, n)
	for i := 0; i < n; i++ {
		selected[i] = indices[i].idx
	}

	for i := 0; i < len(selected)-1; i++ {
		for j := i + 1; j < len(selected); j++ {
			if selected[j] < selected[i] {
				selected[i], selected[j] = selected[j], selected[i]
			}
		}
	}

	result := make([]scoredSentence, n)
	for i, idx := range selected {
		result[i] = scored[idx]
	}

	return result
}

func splitSentences(text string) []string {
	var sentences []string
	var current strings.Builder

	for _, r := range text {
		current.WriteRune(r)
		if r == '.' || r == '!' || r == '?' {
			sentence := strings.TrimSpace(current.String())
			if sentence != "" {
				sentences = append(sentences, sentence)
			}
			current.Reset()
		}
	}

	remainder := strings.TrimSpace(current.String())
	if remainder != "" {
		sentences = append(sentences, remainder)
	}

	if len(sentences) == 0 && text != "" {
		sentences = append(sentences, text)
	}

	return sentences
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	truncated := s[:maxLen]
	lastSpace := strings.LastIndexFunc(truncated, unicode.IsSpace)
	if lastSpace > maxLen/2 {
		truncated = truncated[:lastSpace]
	}

	return strings.TrimSpace(truncated) + "..."
}