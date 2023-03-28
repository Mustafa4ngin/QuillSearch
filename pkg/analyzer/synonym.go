package analyzer

import (
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// SynonymMap stores bidirectional or unidirectional synonym mappings.
type SynonymMap struct {
	synonyms map[string][]string
}

// NewSynonymMap creates an empty synonym map.
func NewSynonymMap() *SynonymMap {
	return &SynonymMap{synonyms: make(map[string][]string)}
}

// Add adds a unidirectional synonym mapping: when 'from' is encountered,
// 'to' terms are added as synonyms.
func (sm *SynonymMap) Add(from string, to ...string) {
	key := strings.ToLower(from)
	for _, t := range to {
		sm.synonyms[key] = append(sm.synonyms[key], strings.ToLower(t))
	}
}

// AddBidirectional makes all given terms synonyms of each other.
func (sm *SynonymMap) AddBidirectional(terms ...string) {
	lower := make([]string, len(terms))
	for i, t := range terms {
		lower[i] = strings.ToLower(t)
	}

	for i, t := range lower {
		for j, s := range lower {
			if i != j {
				sm.synonyms[t] = appendUnique(sm.synonyms[t], s)
			}
		}
	}
}

// Lookup returns the synonyms for a term, or nil if none.
func (sm *SynonymMap) Lookup(term string) []string {
	return sm.synonyms[strings.ToLower(term)]
}

func appendUnique(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	return append(slice, item)
}

// SynonymFilter expands tokens by adding synonyms from a SynonymMap.
// The original token is preserved, and synonym tokens are inserted
// at the same position (multi-position tokens).
type SynonymFilter struct {
	synonymMap *SynonymMap
	expand     bool // if true, keep original and add synonyms; if false, replace
}

// NewSynonymFilter creates a synonym filter that expands tokens with synonyms.
func NewSynonymFilter(sm *SynonymMap) *SynonymFilter {
	return &SynonymFilter{synonymMap: sm, expand: true}
}

// NewSynonymReplaceFilter creates a synonym filter that replaces tokens
// with their synonyms (does not keep the original).
func NewSynonymReplaceFilter(sm *SynonymMap) *SynonymFilter {
	return &SynonymFilter{synonymMap: sm, expand: false}
}

func (f *SynonymFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens)*2)
	for _, tok := range tokens {
		syns := f.synonymMap.Lookup(tok.Term)
		if len(syns) == 0 {
			result = append(result, tok)
			continue
		}

		if f.expand {
			result = append(result, tok)
		}
		for _, syn := range syns {
			result = append(result, document.Token{
				Term:      syn,
				Position:  tok.Position,
				StartByte: tok.StartByte,
				EndByte:   tok.EndByte,
			})
		}
	}
	return result
}
