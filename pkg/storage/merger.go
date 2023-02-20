package storage

import (
	"fmt"
	"os"
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// MergePolicy decides when and which segments to merge.
type MergePolicy interface {
	ShouldMerge(segments []SegmentMeta) [][]int
}

// TieredMergePolicy merges segments when there are enough at the same level.
type TieredMergePolicy struct {
	MaxMergeAtOnce  int
	SegmentsPerTier int
	MaxSegmentSize  int64
}

func NewTieredMergePolicy() *TieredMergePolicy {
	return &TieredMergePolicy{
		MaxMergeAtOnce:  10,
		SegmentsPerTier: 10,
		MaxSegmentSize:  1 << 30, // 1 GB
	}
}

func (p *TieredMergePolicy) ShouldMerge(segments []SegmentMeta) [][]int {
	if len(segments) < p.SegmentsPerTier {
		return nil
	}

	byLevel := make(map[int][]int)
	for i, seg := range segments {
		if seg.ByteSize < p.MaxSegmentSize {
			byLevel[seg.Level] = append(byLevel[seg.Level], i)
		}
	}

	var merges [][]int
	for _, indices := range byLevel {
		if len(indices) >= p.SegmentsPerTier {
			batch := indices
			if len(batch) > p.MaxMergeAtOnce {
				batch = batch[:p.MaxMergeAtOnce]
			}
			merges = append(merges, batch)
		}
	}

	return merges
}

// LogMergePolicy merges every N segments regardless of size.
type LogMergePolicy struct {
	MergeFactor int
}

func NewLogMergePolicy(factor int) *LogMergePolicy {
	if factor < 2 {
		factor = 2
	}
	return &LogMergePolicy{MergeFactor: factor}
}

func (p *LogMergePolicy) ShouldMerge(segments []SegmentMeta) [][]int {
	if len(segments) < p.MergeFactor {
		return nil
	}

	byLevel := make(map[int][]int)
	for i, seg := range segments {
		byLevel[seg.Level] = append(byLevel[seg.Level], i)
	}

	var merges [][]int
	for _, indices := range byLevel {
		if len(indices) >= p.MergeFactor {
			merges = append(merges, indices[:p.MergeFactor])
		}
	}
	return merges
}

// MergeSegments reads multiple segments, combines their posting lists, and
// writes a new merged segment. Returns the path to the new segment.
func MergeSegments(dir string, segID uint64, paths []string) (string, *SegmentMeta, error) {
	allTerms := make(map[string][]*index.PostingList)

	for _, path := range paths {
		reader, err := OpenSegmentReader(path)
		if err != nil {
			return "", nil, fmt.Errorf("merge read %s: %w", path, err)
		}

		for _, term := range reader.Terms() {
			data := reader.GetTerm(term)
			pl, err := index.DecodePostingList(term, data)
			if err != nil {
				return "", nil, fmt.Errorf("merge decode %s/%s: %w", path, term, err)
			}
			allTerms[term] = append(allTerms[term], pl)
		}
	}

	outPath := SegmentPath(dir, segID)
	writer, err := NewSegmentWriter(outPath)
	if err != nil {
		return "", nil, err
	}

	docSet := make(map[uint64]struct{})
	sortedTerms := make([]string, 0, len(allTerms))
	for t := range allTerms {
		sortedTerms = append(sortedTerms, t)
	}
	sort.Strings(sortedTerms)

	for _, term := range sortedTerms {
		lists := allTerms[term]
		merged := lists[0]
		for i := 1; i < len(lists); i++ {
			merged = merged.Union(lists[i])
		}

		for _, p := range merged.Postings {
			docSet[p.DocID] = struct{}{}
		}

		data := merged.Encode()
		ids := merged.DocIDs()
		if len(ids) > 0 {
			writer.AddTerm(term, data, ids[0], ids[len(ids)-1])
		}
	}

	writer.SetDocCount(len(docSet))
	meta, err := writer.Finalize()
	if err != nil {
		return "", nil, err
	}
	meta.ID = segID

	return outPath, meta, nil
}

// RemoveSegmentFiles deletes the given segment files from disk.
func RemoveSegmentFiles(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove segment %s: %w", p, err)
		}
	}
	return nil
}