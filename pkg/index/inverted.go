package index

import (
	"sort"
	"sync"
	"sync/atomic"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// InvertedIndex is an in-memory inverted index that maps terms to posting lists.
// It is the core data structure of the search engine, enabling fast full-text lookups.
// Thread-safe for concurrent reads and writes.
type InvertedIndex struct {
	mu            sync.RWMutex
	postings      map[string]*PostingList
	fieldPostings map[string]map[string]*PostingList
	docCount      atomic.Int64
	docLengths    map[uint64]map[string]int
	docIDMap      map[string]uint64
	reverseIDMap  map[uint64]string
	docTermKeys   map[uint64][]string
	nextDocID     uint64
	analyzer      *analyzer.FieldAnalyzers
	storedFields  map[uint64]map[string]string
	fieldLenSum   map[string]int64
	fieldDocCount map[string]int
}

// NewInvertedIndex creates an empty inverted index with the given analyzer config.
func NewInvertedIndex(fa *analyzer.FieldAnalyzers) *InvertedIndex {
	return &InvertedIndex{
		postings:      make(map[string]*PostingList),
		fieldPostings: make(map[string]map[string]*PostingList),
		docLengths:    make(map[uint64]map[string]int),
		docIDMap:      make(map[string]uint64),
		reverseIDMap:  make(map[uint64]string),
		docTermKeys:   make(map[uint64][]string),
		analyzer:      fa,
		storedFields:  make(map[uint64]map[string]string),
		fieldLenSum:   make(map[string]int64),
		fieldDocCount: make(map[string]int),
	}
}

// IndexDocument adds a document to the index. Each indexable field is
// analyzed and its terms are added to the appropriate posting lists.
// Returns the internal numeric doc ID assigned to this document.
func (idx *InvertedIndex) IndexDocument(doc *document.Document) uint64 {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if existingID, ok := idx.docIDMap[doc.ID]; ok {
		idx.removeDocLocked(existingID)
		idx.docCount.Add(-1)
	}

	docID := idx.nextDocID
	idx.nextDocID++
	idx.docIDMap[doc.ID] = docID
	idx.reverseIDMap[docID] = doc.ID
	idx.docCount.Add(1)

	idx.docLengths[docID] = make(map[string]int)
	idx.storedFields[docID] = make(map[string]string)

	var termKeys []string

	for _, field := range doc.Fields {
		if field.Store {
			idx.storedFields[docID][field.Name] = field.Value
		}

		if !field.Index {
			continue
		}

		tokens := idx.analyzer.AnalyzeField(field.Name, field.Value)
		tokenCount := len(tokens)
		idx.docLengths[docID][field.Name] = tokenCount

		idx.fieldLenSum[field.Name] += int64(tokenCount)
		idx.fieldDocCount[field.Name]++

		positions := make(map[string][]uint32)
		for _, tok := range tokens {
			positions[tok.Term] = append(positions[tok.Term], uint32(tok.Position))
		}

		if _, ok := idx.fieldPostings[field.Name]; !ok {
			idx.fieldPostings[field.Name] = make(map[string]*PostingList)
		}

		for term, pos := range positions {
			globalKey := field.Name + "\x00" + term
			termKeys = append(termKeys, globalKey)

			if _, ok := idx.postings[globalKey]; !ok {
				idx.postings[globalKey] = NewPostingList(term)
			}
			idx.postings[globalKey].Add(docID, pos)

			if _, ok := idx.fieldPostings[field.Name][term]; !ok {
				idx.fieldPostings[field.Name][term] = NewPostingList(term)
			}
			idx.fieldPostings[field.Name][term].Add(docID, pos)
		}
	}

	idx.docTermKeys[docID] = termKeys
	return docID
}

// DeleteDocument removes a document by its string ID.
func (idx *InvertedIndex) DeleteDocument(id string) bool {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	docID, ok := idx.docIDMap[id]
	if !ok {
		return false
	}

	idx.removeDocLocked(docID)
	delete(idx.docIDMap, id)
	delete(idx.reverseIDMap, docID)
	idx.docCount.Add(-1)
	return true
}

func (idx *InvertedIndex) removeDocLocked(docID uint64) {
	if lengths, ok := idx.docLengths[docID]; ok {
		for field, length := range lengths {
			idx.fieldLenSum[field] -= int64(length)
			idx.fieldDocCount[field]--
			if idx.fieldDocCount[field] <= 0 {
				delete(idx.fieldLenSum, field)
				delete(idx.fieldDocCount, field)
			}
		}
	}
	delete(idx.docLengths, docID)
	delete(idx.storedFields, docID)

	termKeys := idx.docTermKeys[docID]
	delete(idx.docTermKeys, docID)

	seen := make(map[string]struct{}, len(termKeys))
	for _, globalKey := range termKeys {
		if _, dup := seen[globalKey]; dup {
			continue
		}
		seen[globalKey] = struct{}{}

		if pl, ok := idx.postings[globalKey]; ok {
			pl.Remove(docID)
			if pl.DocFreq == 0 {
				delete(idx.postings, globalKey)
			}
		}

		sepIdx := 0
		for i := 0; i < len(globalKey); i++ {
			if globalKey[i] == '\x00' {
				sepIdx = i
				break
			}
		}
		field := globalKey[:sepIdx]
		term := globalKey[sepIdx+1:]

		if terms, ok := idx.fieldPostings[field]; ok {
			if pl, ok := terms[term]; ok {
				pl.Remove(docID)
				if pl.DocFreq == 0 {
					delete(terms, term)
				}
			}
			if len(terms) == 0 {
				delete(idx.fieldPostings, field)
			}
		}
	}
}

// GetPostingList returns the posting list for a term in a specific field.
func (idx *InvertedIndex) GetPostingList(field, term string) *PostingList {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if terms, ok := idx.fieldPostings[field]; ok {
		if pl, ok := terms[term]; ok {
			return pl
		}
	}
	return nil
}

// GetPostingListGlobal returns the posting list for a global key (field\x00term).
func (idx *InvertedIndex) GetPostingListGlobal(key string) *PostingList {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.postings[key]
}

// DocCount returns the number of indexed documents.
func (idx *InvertedIndex) DocCount() int64 {
	return idx.docCount.Load()
}

// DocLength returns the length (number of tokens) of a field in a document.
func (idx *InvertedIndex) DocLength(docID uint64, field string) int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if lengths, ok := idx.docLengths[docID]; ok {
		return lengths[field]
	}
	return 0
}

// AvgDocLength returns the average document length for a field.
func (idx *InvertedIndex) AvgDocLength(field string) float64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	count := idx.fieldDocCount[field]
	if count == 0 {
		return 0
	}
	return float64(idx.fieldLenSum[field]) / float64(count)
}

// GetStoredFields returns the stored fields for a document.
func (idx *InvertedIndex) GetStoredFields(docID uint64) map[string]string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if fields, ok := idx.storedFields[docID]; ok {
		result := make(map[string]string, len(fields))
		for k, v := range fields {
			result[k] = v
		}
		return result
	}
	return nil
}

// ResolveDocID converts a string document ID to its internal numeric ID.
func (idx *InvertedIndex) ResolveDocID(id string) (uint64, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	docID, ok := idx.docIDMap[id]
	return docID, ok
}

// Terms returns all unique terms across all fields.
func (idx *InvertedIndex) Terms() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	seen := make(map[string]struct{})
	for _, pl := range idx.postings {
		seen[pl.Term] = struct{}{}
	}

	terms := make([]string, 0, len(seen))
	for t := range seen {
		terms = append(terms, t)
	}
	sort.Strings(terms)
	return terms
}

// FieldTerms returns all terms for a specific field.
func (idx *InvertedIndex) FieldTerms(field string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	terms, ok := idx.fieldPostings[field]
	if !ok {
		return nil
	}

	result := make([]string, 0, len(terms))
	for t := range terms {
		result = append(result, t)
	}
	sort.Strings(result)
	return result
}

// FieldDocFreq returns the number of documents containing term in field.
func (idx *InvertedIndex) FieldDocFreq(field, term string) int {
	pl := idx.GetPostingList(field, term)
	if pl == nil {
		return 0
	}
	return pl.DocFreq
}

// AllDocIDs returns all internal document IDs currently in the index.
func (idx *InvertedIndex) AllDocIDs() []uint64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	ids := make([]uint64, 0, len(idx.docIDMap))
	for _, id := range idx.docIDMap {
		ids = append(ids, id)
	}
	return ids
}

// ExternalID converts an internal numeric doc ID back to the string ID.
func (idx *InvertedIndex) ExternalID(internalID uint64) (string, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	ext, ok := idx.reverseIDMap[internalID]
	return ext, ok
}