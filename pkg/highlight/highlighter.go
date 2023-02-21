package highlight

import (
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Highlighter marks matching terms in text by wrapping them with
// configurable pre/post tags.
type Highlighter struct {
	preTag   string
	postTag  string
	analyzer *analyzer.Analyzer
}

// NewHighlighter creates a highlighter with the given tags and analyzer.
func NewHighlighter(preTag, postTag string, a *analyzer.Analyzer) *Highlighter {
	return &Highlighter{
		preTag:   preTag,
		postTag:  postTag,
		analyzer: a,
	}
}

// DefaultHighlighter creates a highlighter with <b>...</b> tags.
func DefaultHighlighter() *Highlighter {
	return NewHighlighter("<b>", "</b>", analyzer.StandardAnalyzer())
}

// Highlight wraps matching terms in the text with the configured tags.
// It preserves the original casing and structure of the text while
// highlighting only the matching portions.
func (h *Highlighter) Highlight(text string, queryTerms []string) string {
	if text == "" || len(queryTerms) == 0 {
		return text
	}

	termSet := make(map[string]struct{})
	for _, t := range queryTerms {
		termSet[strings.ToLower(t)] = struct{}{}
	}

	tokens := h.analyzer.Analyze(text)

	var spans []span

	for _, tok := range tokens {
		if _, ok := termSet[tok.Term]; ok {
			spans = append(spans, span{tok.StartByte, tok.EndByte})
		}
	}

	if len(spans) == 0 {
		return text
	}

	spans = mergeOverlapping(spans)

	var b strings.Builder
	b.Grow(len(text) + len(spans)*(len(h.preTag)+len(h.postTag)))

	lastEnd := 0
	for _, s := range spans {
		if s.start > lastEnd {
			b.WriteString(text[lastEnd:s.start])
		}
		b.WriteString(h.preTag)
		b.WriteString(text[s.start:s.end])
		b.WriteString(h.postTag)
		lastEnd = s.end
	}
	if lastEnd < len(text) {
		b.WriteString(text[lastEnd:])
	}

	return b.String()
}

// HighlightFields highlights matching terms in multiple fields.
func (h *Highlighter) HighlightFields(doc *document.Document, queryTerms []string) map[string]string {
	result := make(map[string]string)
	for _, field := range doc.StoredFields() {
		result[field.Name] = h.Highlight(field.Value, queryTerms)
	}
	return result
}

type span struct {
	start, end int
}

func mergeOverlapping(spans []span) []span {
	if len(spans) <= 1 {
		return spans
	}

	merged := []span{spans[0]}
	for i := 1; i < len(spans); i++ {
		last := &merged[len(merged)-1]
		if spans[i].start <= last.end {
			if spans[i].end > last.end {
				last.end = spans[i].end
			}
		} else {
			merged = append(merged, spans[i])
		}
	}
	return merged
}