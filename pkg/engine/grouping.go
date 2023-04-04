package engine

import (
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// GroupBy groups search results by a field value, returning the top N
// results per group. This is useful for displaying diverse results.
type GroupBy struct {
	Field    string
	MaxPerGroup int
}

// GroupedResult holds the search results for a single group.
type GroupedResult struct {
	Key   string
	Hits  []document.SearchResult
	Total int // total matching docs in this group (before truncation)
}

// GroupedResults holds all grouped results with metadata.
type GroupedResults struct {
	Groups   []GroupedResult
	Total    int // total documents across all groups
	QueryMS  int64
}

// NewGroupBy creates a new grouper for the given field.
func NewGroupBy(field string, maxPerGroup int) *GroupBy {
	if maxPerGroup <= 0 {
		maxPerGroup = 3
	}
	return &GroupBy{Field: field, MaxPerGroup: maxPerGroup}
}

// Apply groups the search results by field value.
func (g *GroupBy) Apply(results *document.SearchResults) *GroupedResults {
	if results == nil {
		return &GroupedResults{}
	}

	// Group results by field value
	groups := make(map[string][]document.SearchResult)
	order := make([]string, 0)

	for _, hit := range results.Hits {
		key := hit.Fields[g.Field]
		if _, exists := groups[key]; !exists {
			order = append(order, key)
		}
		groups[key] = append(groups[key], hit)
	}

	// Build grouped results maintaining the order of first appearance
	grouped := &GroupedResults{
		Groups:  make([]GroupedResult, 0, len(groups)),
		Total:   results.Total,
		QueryMS: results.QueryMS,
	}

	for _, key := range order {
		hits := groups[key]
		total := len(hits)

		// Sort each group by score descending
		sort.Slice(hits, func(i, j int) bool {
			return hits[i].Score > hits[j].Score
		})

		// Truncate to max per group
		if len(hits) > g.MaxPerGroup {
			hits = hits[:g.MaxPerGroup]
		}

		grouped.Groups = append(grouped.Groups, GroupedResult{
			Key:   key,
			Hits:  hits,
			Total: total,
		})
	}

	return grouped
}

// SortGroupsBySize sorts groups by total count descending.
func (gr *GroupedResults) SortGroupsBySize() {
	sort.Slice(gr.Groups, func(i, j int) bool {
		return gr.Groups[i].Total > gr.Groups[j].Total
	})
}

// SortGroupsByKey sorts groups alphabetically by key.
func (gr *GroupedResults) SortGroupsByKey() {
	sort.Slice(gr.Groups, func(i, j int) bool {
		return gr.Groups[i].Key < gr.Groups[j].Key
	})
}

// GroupCount returns the number of unique groups.
func (gr *GroupedResults) GroupCount() int {
	return len(gr.Groups)
}
