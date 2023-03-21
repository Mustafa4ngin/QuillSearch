package query

import (
	"strconv"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// Executor evaluates a query AST against an inverted index, returning
// matching document IDs with scores.
type Executor struct {
	idx          *index.InvertedIndex
	defaultField string
}

// NewExecutor creates a query executor for the given index.
func NewExecutor(idx *index.InvertedIndex, defaultField string) *Executor {
	return &Executor{idx: idx, defaultField: defaultField}
}

// DocScore pairs a document ID with its relevance score.
type DocScore struct {
	DocID uint64
	Score float64
}

// Execute evaluates the query and returns matching document scores.
func (e *Executor) Execute(node *Node) []DocScore {
	pl := e.evaluate(node, e.defaultField)
	if pl == nil {
		return nil
	}

	results := make([]DocScore, len(pl.Postings))
	for i, p := range pl.Postings {
		score := float64(p.TermFreq) * node.Boost
		results[i] = DocScore{DocID: p.DocID, Score: score}
	}
	return results
}

// ExecuteCollect evaluates and returns just the matching doc IDs.
func (e *Executor) ExecuteCollect(node *Node) []uint64 {
	pl := e.evaluate(node, e.defaultField)
	if pl == nil {
		return nil
	}
	return pl.DocIDs()
}

func (e *Executor) evaluate(node *Node, field string) *index.PostingList {
	switch node.Type {
	case NodeTerm:
		return e.idx.GetPostingList(field, node.Term)

	case NodePhrase:
		return e.evaluatePhrase(node, field)

	case NodeBoolAnd:
		return e.evaluateAnd(node, field)

	case NodeBoolOr:
		return e.evaluateOr(node, field)

	case NodeBoolNot:
		return e.evaluateNot(node, field)

	case NodeField:
		if len(node.Children) > 0 {
			return e.evaluate(node.Children[0], node.Field)
		}
		return nil

	case NodeWildcard:
		return e.evaluateWildcard(node, field)

	case NodeMatchAll:
		return e.evaluateMatchAll(field)

	case NodeRange:
		return e.evaluateRange(node)

	case NodeFuzzy:
		return e.evaluateFuzzy(node, field)

	default:
		return nil
	}
}

func (e *Executor) evaluatePhrase(node *Node, field string) *index.PostingList {
	words := strings.Fields(strings.ToLower(node.Term))
	if len(words) == 0 {
		return nil
	}

	firstPL := e.idx.GetPostingList(field, words[0])
	if firstPL == nil {
		return nil
	}

	if len(words) == 1 {
		return firstPL
	}

	wordPLs := make([]*index.PostingList, len(words))
	wordPLs[0] = firstPL
	for i := 1; i < len(words); i++ {
		pl := e.idx.GetPostingList(field, words[i])
		if pl == nil {
			return nil
		}
		wordPLs[i] = pl
	}

	candidates := wordPLs[0]
	for i := 1; i < len(wordPLs); i++ {
		candidates = candidates.Intersect(wordPLs[i])
	}

	result := index.NewPostingList(node.Term)
	for _, posting := range candidates.Postings {
		if phraseMatch(wordPLs, posting.DocID, len(words)) {
			result.Add(posting.DocID, posting.Positions)
		}
	}

	return result
}

func phraseMatch(wordPLs []*index.PostingList, docID uint64, wordCount int) bool {
	positions := make([][]uint32, wordCount)
	for i, pl := range wordPLs {
		p := pl.Get(docID)
		if p == nil {
			return false
		}
		positions[i] = p.Positions
	}

	for _, startPos := range positions[0] {
		found := true
		for offset := 1; offset < wordCount; offset++ {
			expectedPos := startPos + uint32(offset)
			if !containsPos(positions[offset], expectedPos) {
				found = false
				break
			}
		}
		if found {
			return true
		}
	}
	return false
}

func containsPos(positions []uint32, target uint32) bool {
	lo, hi := 0, len(positions)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		if positions[mid] == target {
			return true
		} else if positions[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return false
}

func (e *Executor) evaluateAnd(node *Node, field string) *index.PostingList {
	if len(node.Children) == 0 {
		return nil
	}

	result := e.evaluate(node.Children[0], field)
	if result == nil {
		return nil
	}

	for i := 1; i < len(node.Children); i++ {
		child := e.evaluate(node.Children[i], field)
		if child == nil {
			return nil
		}
		result = result.Intersect(child)
		if result.DocFreq == 0 {
			return nil
		}
	}

	return result
}

func (e *Executor) evaluateOr(node *Node, field string) *index.PostingList {
	if len(node.Children) == 0 {
		return nil
	}

	result := e.evaluate(node.Children[0], field)
	for i := 1; i < len(node.Children); i++ {
		child := e.evaluate(node.Children[i], field)
		if child == nil {
			continue
		}
		if result == nil {
			result = child
		} else {
			result = result.Union(child)
		}
	}

	return result
}

func (e *Executor) evaluateNot(node *Node, field string) *index.PostingList {
	if len(node.Children) == 0 {
		return nil
	}

	allDocs := e.evaluateMatchAll(field)
	if allDocs == nil {
		return nil
	}

	exclude := e.evaluate(node.Children[0], field)
	if exclude == nil {
		return allDocs
	}

	return allDocs.Subtract(exclude)
}

func (e *Executor) evaluateWildcard(node *Node, field string) *index.PostingList {
	pattern := strings.ToLower(node.Term)
	prefix := strings.TrimSuffix(pattern, "*")

	terms := e.idx.FieldTerms(field)
	var result *index.PostingList

	for _, term := range terms {
		if strings.HasPrefix(term, prefix) {
			pl := e.idx.GetPostingList(field, term)
			if pl == nil {
				continue
			}
			if result == nil {
				result = pl
			} else {
				result = result.Union(pl)
			}
		}
	}

	return result
}

func (e *Executor) evaluateRange(node *Node) *index.PostingList {
	field := node.Field
	terms := e.idx.FieldTerms(field)
	var result *index.PostingList

	for _, term := range terms {
		val, err := strconv.ParseFloat(term, 64)
		if err != nil {
			continue
		}

		inRange := true
		if node.MinInclusive {
			if val < node.Min {
				inRange = false
			}
		} else {
			if val <= node.Min {
				inRange = false
			}
		}
		if node.MaxInclusive {
			if val > node.Max {
				inRange = false
			}
		} else {
			if val >= node.Max {
				inRange = false
			}
		}

		if inRange {
			pl := e.idx.GetPostingList(field, term)
			if pl == nil {
				continue
			}
			if result == nil {
				result = pl
			} else {
				result = result.Union(pl)
			}
		}
	}

	return result
}

func (e *Executor) evaluateFuzzy(node *Node, field string) *index.PostingList {
	terms := e.idx.FieldTerms(field)
	var result *index.PostingList

	for _, term := range terms {
		if LevenshteinDistance(node.Term, term) <= node.MaxEdits {
			pl := e.idx.GetPostingList(field, term)
			if pl == nil {
				continue
			}
			if result == nil {
				result = pl
			} else {
				result = result.Union(pl)
			}
		}
	}

	return result
}

func (e *Executor) evaluateMatchAll(field string) *index.PostingList {
	allIDs := e.idx.AllDocIDs()
	if len(allIDs) == 0 {
		return nil
	}

	result := index.NewPostingList("*")
	for _, id := range allIDs {
		result.Postings = append(result.Postings, index.Posting{
			DocID:    id,
			TermFreq: 1,
		})
		result.DocFreq++
	}
	return result
}