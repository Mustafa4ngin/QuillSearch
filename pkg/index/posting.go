package index

import (
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/internal/encoding"
)

// Posting represents a single occurrence of a term in a document.
type Posting struct {
	DocID     uint64
	TermFreq  uint32
	Positions []uint32
}

// PostingList is an ordered list of postings for a single term.
// It maintains document IDs in ascending order for efficient merging
// and intersection operations.
type PostingList struct {
	Term     string
	Postings []Posting
	DocFreq  int
}

// NewPostingList creates an empty posting list for the given term.
func NewPostingList(term string) *PostingList {
	return &PostingList{
		Term:     term,
		Postings: make([]Posting, 0, 8),
	}
}

// Add inserts a posting for the given document. If a posting for
// docID already exists, it merges positions and updates term frequency.
// Optimized: if docID is greater than all existing IDs (monotonic insert),
// it appends directly in O(1) instead of O(n) splice.
func (pl *PostingList) Add(docID uint64, positions []uint32) {
	n := len(pl.Postings)
	if n > 0 && pl.Postings[n-1].DocID == docID {
		existing := &pl.Postings[n-1]
		existing.Positions = mergePositions(existing.Positions, positions)
		existing.TermFreq = uint32(len(existing.Positions))
		return
	}

	if n == 0 || docID > pl.Postings[n-1].DocID {
		pl.Postings = append(pl.Postings, Posting{
			DocID:     docID,
			TermFreq:  uint32(len(positions)),
			Positions: positions,
		})
		pl.DocFreq++
		return
	}

	idx := sort.Search(n, func(i int) bool {
		return pl.Postings[i].DocID >= docID
	})

	if idx < n && pl.Postings[idx].DocID == docID {
		existing := &pl.Postings[idx]
		existing.Positions = mergePositions(existing.Positions, positions)
		existing.TermFreq = uint32(len(existing.Positions))
		return
	}

	post := Posting{
		DocID:     docID,
		TermFreq:  uint32(len(positions)),
		Positions: positions,
	}

	pl.Postings = append(pl.Postings, Posting{})
	copy(pl.Postings[idx+1:], pl.Postings[idx:])
	pl.Postings[idx] = post
	pl.DocFreq++
}

// Remove removes the posting for the given docID. Returns true if found.
func (pl *PostingList) Remove(docID uint64) bool {
	idx := sort.Search(len(pl.Postings), func(i int) bool {
		return pl.Postings[i].DocID >= docID
	})
	if idx >= len(pl.Postings) || pl.Postings[idx].DocID != docID {
		return false
	}
	pl.Postings = append(pl.Postings[:idx], pl.Postings[idx+1:]...)
	pl.DocFreq--
	return true
}

// Get returns the posting for the given docID or nil if not found.
func (pl *PostingList) Get(docID uint64) *Posting {
	idx := sort.Search(len(pl.Postings), func(i int) bool {
		return pl.Postings[i].DocID >= docID
	})
	if idx < len(pl.Postings) && pl.Postings[idx].DocID == docID {
		return &pl.Postings[idx]
	}
	return nil
}

// Contains returns true if the posting list has an entry for docID.
func (pl *PostingList) Contains(docID uint64) bool {
	return pl.Get(docID) != nil
}

// DocIDs returns all document IDs in the posting list.
func (pl *PostingList) DocIDs() []uint64 {
	ids := make([]uint64, len(pl.Postings))
	for i, p := range pl.Postings {
		ids[i] = p.DocID
	}
	return ids
}

// Intersect returns a new posting list containing only documents present
// in both lists.
func (pl *PostingList) Intersect(other *PostingList) *PostingList {
	result := NewPostingList(pl.Term)
	i, j := 0, 0

	for i < len(pl.Postings) && j < len(other.Postings) {
		a, b := pl.Postings[i].DocID, other.Postings[j].DocID
		if a == b {
			result.Postings = append(result.Postings, pl.Postings[i])
			result.DocFreq++
			i++
			j++
		} else if a < b {
			i++
		} else {
			j++
		}
	}

	return result
}

// Union returns a new posting list containing documents from either list.
func (pl *PostingList) Union(other *PostingList) *PostingList {
	result := NewPostingList(pl.Term)
	i, j := 0, 0

	for i < len(pl.Postings) && j < len(other.Postings) {
		a, b := pl.Postings[i].DocID, other.Postings[j].DocID
		if a == b {
			result.Postings = append(result.Postings, pl.Postings[i])
			result.DocFreq++
			i++
			j++
		} else if a < b {
			result.Postings = append(result.Postings, pl.Postings[i])
			result.DocFreq++
			i++
		} else {
			result.Postings = append(result.Postings, other.Postings[j])
			result.DocFreq++
			j++
		}
	}

	for ; i < len(pl.Postings); i++ {
		result.Postings = append(result.Postings, pl.Postings[i])
		result.DocFreq++
	}
	for ; j < len(other.Postings); j++ {
		result.Postings = append(result.Postings, other.Postings[j])
		result.DocFreq++
	}

	return result
}

// Subtract returns a new posting list with documents in pl but not in other.
func (pl *PostingList) Subtract(other *PostingList) *PostingList {
	result := NewPostingList(pl.Term)
	j := 0

	for i := 0; i < len(pl.Postings); i++ {
		for j < len(other.Postings) && other.Postings[j].DocID < pl.Postings[i].DocID {
			j++
		}
		if j >= len(other.Postings) || other.Postings[j].DocID != pl.Postings[i].DocID {
			result.Postings = append(result.Postings, pl.Postings[i])
			result.DocFreq++
		}
	}

	return result
}

// Encode serializes the posting list using delta-encoded variable-byte format.
func (pl *PostingList) Encode() []byte {
	enc := encoding.NewVByteEncoder()

	enc.Encode(uint64(len(pl.Postings)))

	docIDs := make([]uint64, len(pl.Postings))
	for i, p := range pl.Postings {
		docIDs[i] = p.DocID
	}
	deltas := encoding.DeltaEncode(docIDs)

	for i, p := range pl.Postings {
		enc.Encode(deltas[i])
		enc.Encode(uint64(p.TermFreq))

		posDeltas := make([]uint64, len(p.Positions))
		if len(p.Positions) > 0 {
			posDeltas[0] = uint64(p.Positions[0])
			for j := 1; j < len(p.Positions); j++ {
				posDeltas[j] = uint64(p.Positions[j] - p.Positions[j-1])
			}
		}
		enc.Encode(uint64(len(posDeltas)))
		enc.EncodeAll(posDeltas)
	}

	return enc.Bytes()
}

// DecodePostingList deserializes a posting list from encoded bytes.
func DecodePostingList(term string, data []byte) (*PostingList, error) {
	dec := encoding.NewVByteDecoder(data)

	count, err := dec.Decode()
	if err != nil {
		return nil, err
	}

	pl := &PostingList{
		Term:     term,
		Postings: make([]Posting, 0, int(count)),
	}

	var prevDocID uint64
	for i := uint64(0); i < count; i++ {
		delta, err := dec.Decode()
		if err != nil {
			return nil, err
		}
		docID := prevDocID + delta
		prevDocID = docID

		tf, err := dec.Decode()
		if err != nil {
			return nil, err
		}

		posCount, err := dec.Decode()
		if err != nil {
			return nil, err
		}

		positions := make([]uint32, posCount)
		var prevPos uint32
		for j := uint64(0); j < posCount; j++ {
			posDelta, err := dec.Decode()
			if err != nil {
				return nil, err
			}
			positions[j] = prevPos + uint32(posDelta)
			prevPos = positions[j]
		}

		pl.Postings = append(pl.Postings, Posting{
			DocID:     docID,
			TermFreq:  uint32(tf),
			Positions: positions,
		})
		pl.DocFreq++
	}

	return pl, nil
}

func mergePositions(a, b []uint32) []uint32 {
	merged := make([]uint32, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			merged = append(merged, a[i])
			i++
			j++
		} else if a[i] < b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}