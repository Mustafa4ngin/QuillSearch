package storage

// SegmentBloomWriter wraps a SegmentWriter with an associated BloomFilter
// that tracks which terms exist in the segment for fast negative lookups.
type SegmentBloomWriter struct {
	writer *SegmentWriter
	bloom  *BloomFilter
	terms  int
}

// NewSegmentBloomWriter creates a segment writer with an attached bloom filter.
// expectedTerms is the estimated number of unique terms for optimal filter sizing.
func NewSegmentBloomWriter(path string, expectedTerms uint) (*SegmentBloomWriter, error) {
	w, err := NewSegmentWriter(path)
	if err != nil {
		return nil, err
	}
	if expectedTerms == 0 {
		expectedTerms = 1000
	}
	return &SegmentBloomWriter{
		writer: w,
		bloom:  NewBloomFilter(expectedTerms, 0.01),
	}, nil
}

// AddTerm adds a term to both the segment and the bloom filter.
func (sbw *SegmentBloomWriter) AddTerm(term string, postingData []byte, minDocID, maxDocID uint64) {
	sbw.writer.AddTerm(term, postingData, minDocID, maxDocID)
	sbw.bloom.Insert(term)
	sbw.terms++
}

// SetDocCount sets the document count on the underlying segment writer.
func (sbw *SegmentBloomWriter) SetDocCount(n int) {
	sbw.writer.SetDocCount(n)
}

// Finalize writes the segment to disk and returns its metadata along
// with the populated bloom filter.
func (sbw *SegmentBloomWriter) Finalize() (*SegmentMeta, *BloomFilter, error) {
	meta, err := sbw.writer.Finalize()
	if err != nil {
		return nil, nil, err
	}
	return meta, sbw.bloom, nil
}

// BloomFilter returns the bloom filter (can be used before Finalize too).
func (sbw *SegmentBloomWriter) BloomFilter() *BloomFilter {
	return sbw.bloom
}

// SegmentBloomReader wraps a SegmentReader with a BloomFilter for fast
// term existence checks. The Contains check avoids disk reads for terms
// that are definitely not in the segment.
type SegmentBloomReader struct {
	reader *SegmentReader
	bloom  *BloomFilter
}

// NewSegmentBloomReader creates a bloom-filtered segment reader.
func NewSegmentBloomReader(reader *SegmentReader, bloom *BloomFilter) *SegmentBloomReader {
	return &SegmentBloomReader{
		reader: reader,
		bloom:  bloom,
	}
}

// OpenSegmentBloomReader opens a segment and builds a bloom filter from its terms.
func OpenSegmentBloomReader(path string) (*SegmentBloomReader, error) {
	reader, err := OpenSegmentReader(path)
	if err != nil {
		return nil, err
	}

	terms := reader.Terms()
	bloom := NewBloomFilter(uint(len(terms)+1), 0.01)
	for _, t := range terms {
		bloom.Insert(t)
	}

	return &SegmentBloomReader{
		reader: reader,
		bloom:  bloom,
	}, nil
}

// MayContain returns false if the term is definitely not in the segment.
// A true result means the term might be present (check with GetTerm).
func (sbr *SegmentBloomReader) MayContain(term string) bool {
	return sbr.bloom.Contains(term)
}

// GetTerm returns the posting data for a term, first checking the bloom
// filter to skip disk reads for absent terms.
func (sbr *SegmentBloomReader) GetTerm(term string) []byte {
	if !sbr.bloom.Contains(term) {
		return nil // definitely not in segment
	}
	return sbr.reader.GetTerm(term)
}

// Terms returns all terms in the underlying segment.
func (sbr *SegmentBloomReader) Terms() []string {
	return sbr.reader.Terms()
}

// TermCount returns the number of terms in the segment.
func (sbr *SegmentBloomReader) TermCount() int {
	return sbr.reader.TermCount()
}

// BloomFilter returns the bloom filter for external inspection.
func (sbr *SegmentBloomReader) BloomFilter() *BloomFilter {
	return sbr.bloom
}

// FalsePositiveRate returns the estimated false positive rate of the bloom filter.
func (sbr *SegmentBloomReader) FalsePositiveRate() float64 {
	return sbr.bloom.FalsePositiveRate()
}

// SegmentBloomIndex maintains a collection of bloom-filtered segment readers
// for efficient multi-segment term lookups.
type SegmentBloomIndex struct {
	readers []*SegmentBloomReader
}

// NewSegmentBloomIndex creates an index of bloom-filtered segment readers.
func NewSegmentBloomIndex() *SegmentBloomIndex {
	return &SegmentBloomIndex{}
}

// AddReader adds a bloom-filtered segment reader to the index.
func (sbi *SegmentBloomIndex) AddReader(reader *SegmentBloomReader) {
	sbi.readers = append(sbi.readers, reader)
}

// SearchTerm finds all segments that may contain the given term using bloom
// filters, then retrieves the actual posting data from matching segments.
func (sbi *SegmentBloomIndex) SearchTerm(term string) [][]byte {
	var results [][]byte
	for _, reader := range sbi.readers {
		if !reader.MayContain(term) {
			continue
		}
		data := reader.GetTerm(term)
		if data != nil {
			results = append(results, data)
		}
	}
	return results
}

// SegmentCount returns the number of segments in the index.
func (sbi *SegmentBloomIndex) SegmentCount() int {
	return len(sbi.readers)
}

// FilteredSegments returns how many segments the bloom filter skipped
// for the given term (i.e., definitely did not contain it).
func (sbi *SegmentBloomIndex) FilteredSegments(term string) int {
	filtered := 0
	for _, reader := range sbi.readers {
		if !reader.MayContain(term) {
			filtered++
		}
	}
	return filtered
}