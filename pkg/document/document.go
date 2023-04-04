package document

import (
	"fmt"
	"strings"
	"time"
)

// FieldType represents the type of a document field.
type FieldType int

const (
	FieldText FieldType = iota
	FieldKeyword
	FieldNumeric
	FieldBool
	FieldDateTime
)

func (ft FieldType) String() string {
	switch ft {
	case FieldText:
		return "text"
	case FieldKeyword:
		return "keyword"
	case FieldNumeric:
		return "numeric"
	case FieldBool:
		return "bool"
	case FieldDateTime:
		return "datetime"
	default:
		return "unknown"
	}
}

// Token represents a single token produced by a tokenizer.
type Token struct {
	Term      string
	Position  int
	StartByte int
	EndByte   int
}

func (t Token) String() string {
	return fmt.Sprintf("Token(%q, pos=%d, [%d:%d])", t.Term, t.Position, t.StartByte, t.EndByte)
}

// Field represents a single field within a document.
type Field struct {
	Name  string
	Value string
	Type  FieldType
	Store bool
	Index bool
}

// NewTextField creates a text field that is both indexed and stored.
func NewTextField(name, value string) Field {
	return Field{
		Name:  name,
		Value: value,
		Type:  FieldText,
		Store: true,
		Index: true,
	}
}

// NewKeywordField creates a keyword field (not analyzed, exact match).
func NewKeywordField(name, value string) Field {
	return Field{
		Name:  name,
		Value: value,
		Type:  FieldKeyword,
		Store: true,
		Index: true,
	}
}

// NewStoredField creates a field that is stored but not indexed.
func NewStoredField(name, value string) Field {
	return Field{
		Name:  name,
		Value: value,
		Type:  FieldText,
		Store: true,
		Index: false,
	}
}

// Document represents a searchable document with an ID and multiple fields.
type Document struct {
	ID        string
	Fields    []Field
	CreatedAt time.Time
	fieldMap  map[string]int
}

// NewDocument creates a new document with the given ID.
func NewDocument(id string) *Document {
	return &Document{
		ID:        id,
		Fields:    make([]Field, 0, 4),
		CreatedAt: time.Now(),
		fieldMap:  make(map[string]int),
	}
}

// AddField adds a field to the document. If a field with the same name
// already exists, it is replaced.
func (d *Document) AddField(f Field) {
	if idx, ok := d.fieldMap[f.Name]; ok {
		d.Fields[idx] = f
		return
	}
	d.fieldMap[f.Name] = len(d.Fields)
	d.Fields = append(d.Fields, f)
}

// GetField returns the field with the given name and true, or an empty
// field and false if not found.
func (d *Document) GetField(name string) (Field, bool) {
	if idx, ok := d.fieldMap[name]; ok {
		return d.Fields[idx], true
	}
	return Field{}, false
}

// FieldNames returns all field names in insertion order.
func (d *Document) FieldNames() []string {
	names := make([]string, len(d.Fields))
	for i, f := range d.Fields {
		names[i] = f.Name
	}
	return names
}

// IndexableFields returns only fields that have Index=true.
func (d *Document) IndexableFields() []Field {
	result := make([]Field, 0, len(d.Fields))
	for _, f := range d.Fields {
		if f.Index {
			result = append(result, f)
		}
	}
	return result
}

// StoredFields returns only fields that have Store=true.
func (d *Document) StoredFields() []Field {
	result := make([]Field, 0, len(d.Fields))
	for _, f := range d.Fields {
		if f.Store {
			result = append(result, f)
		}
	}
	return result
}

// String returns a human-readable representation of the document.
func (d *Document) String() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Document(id=%q, fields=[", d.ID))
	for i, f := range d.Fields {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(fmt.Sprintf("%s:%s", f.Name, f.Type))
	}
	b.WriteString("])")
	return b.String()
}

// SearchResult represents a single search result with scoring info.
type SearchResult struct {
	DocID     string
	Score     float64
	Fields    map[string]string
	Fragments map[string][]string
}

// SearchResults holds a collection of search results and metadata.
type SearchResults struct {
	Hits     []SearchResult
	Total    int
	MaxScore float64
	QueryMS  int64
}

// Deduplicate removes duplicate documents from search results based on
// a specific field value. When duplicates are found, the one with the
// highest score is kept.
func (sr *SearchResults) Deduplicate(field string) *SearchResults {
	seen := make(map[string]int) // field value -> index in result
	var deduplicated []SearchResult

	for _, hit := range sr.Hits {
		key := hit.Fields[field]
		if existingIdx, ok := seen[key]; ok {
			// Keep the one with higher score
			if hit.Score > deduplicated[existingIdx].Score {
				deduplicated[existingIdx] = hit
			}
		} else {
			seen[key] = len(deduplicated)
			deduplicated = append(deduplicated, hit)
		}
	}

	return &SearchResults{
		Hits:     deduplicated,
		Total:    len(deduplicated),
		MaxScore: sr.MaxScore,
		QueryMS:  sr.QueryMS,
	}
}

// DeduplicateByDocID removes duplicate documents based on DocID.
func (sr *SearchResults) DeduplicateByDocID() *SearchResults {
	seen := make(map[string]bool)
	var deduplicated []SearchResult

	for _, hit := range sr.Hits {
		if !seen[hit.DocID] {
			seen[hit.DocID] = true
			deduplicated = append(deduplicated, hit)
		}
	}

	return &SearchResults{
		Hits:     deduplicated,
		Total:    len(deduplicated),
		MaxScore: sr.MaxScore,
		QueryMS:  sr.QueryMS,
	}
}

// TermFrequency returns the number of times a term appears in a token list.
func TermFrequency(tokens []Token, term string) int {
	count := 0
	for _, t := range tokens {
		if t.Term == term {
			count++
		}
	}
	return count
}

// UniqueTerms returns deduplicated terms from a token list preserving order.
func UniqueTerms(tokens []Token) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if _, ok := seen[t.Term]; !ok {
			seen[t.Term] = struct{}{}
			result = append(result, t.Term)
		}
	}
	return result
}