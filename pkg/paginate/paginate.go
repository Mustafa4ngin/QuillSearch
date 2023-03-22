package paginate

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Paginator provides offset-based pagination over search results.
type Paginator struct {
	PageSize int
	Page     int // 1-based page number
}

// NewPaginator creates a new paginator with the given page size and page number.
func NewPaginator(pageSize, page int) *Paginator {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}
	return &Paginator{PageSize: pageSize, Page: page}
}

// Apply returns a paginated subset of search results and updates Total.
func (p *Paginator) Apply(results *document.SearchResults) *PaginatedResults {
	total := len(results.Hits)
	totalPages := (total + p.PageSize - 1) / p.PageSize
	if totalPages == 0 {
		totalPages = 1
	}

	page := p.Page
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * p.PageSize
	end := start + p.PageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	return &PaginatedResults{
		Hits:       results.Hits[start:end],
		Total:      total,
		Page:       page,
		PageSize:   p.PageSize,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// PaginatedResults wraps search results with pagination metadata.
type PaginatedResults struct {
	Hits       []document.SearchResult
	Total      int
	Page       int
	PageSize   int
	TotalPages int
	HasNext    bool
	HasPrev    bool
}

// SearchCursor provides cursor-based pagination using opaque cursors.
// This is more efficient than offset-based pagination for large result sets.
type SearchCursor struct {
	pageSize int
}

// NewSearchCursor creates a new cursor-based paginator.
func NewSearchCursor(pageSize int) *SearchCursor {
	if pageSize <= 0 {
		pageSize = 10
	}
	return &SearchCursor{pageSize: pageSize}
}

// CursorPage holds a page of results with cursor tokens for navigation.
type CursorPage struct {
	Hits       []document.SearchResult
	NextCursor string // opaque token for next page, empty if no more results
	PrevCursor string // opaque token for previous page, empty if on first page
	HasMore    bool
	Total      int
}

// FirstPage returns the first page of results with a cursor for the next page.
func (sc *SearchCursor) FirstPage(results *document.SearchResults) *CursorPage {
	return sc.pageAt(results, 0)
}

// NextPage decodes the cursor and returns the next page of results.
func (sc *SearchCursor) NextPage(results *document.SearchResults, cursor string) (*CursorPage, error) {
	offset, err := decodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	return sc.pageAt(results, offset), nil
}

// PrevPage decodes the cursor and returns the previous page of results.
func (sc *SearchCursor) PrevPage(results *document.SearchResults, cursor string) (*CursorPage, error) {
	offset, err := decodeCursor(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	return sc.pageAt(results, offset), nil
}

func (sc *SearchCursor) pageAt(results *document.SearchResults, offset int) *CursorPage {
	total := len(results.Hits)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}

	end := offset + sc.pageSize
	if end > total {
		end = total
	}

	page := &CursorPage{
		Hits:    results.Hits[offset:end],
		HasMore: end < total,
		Total:   total,
	}

	if end < total {
		page.NextCursor = encodeCursor(end)
	}
	if offset > 0 {
		prevOffset := offset - sc.pageSize
		if prevOffset < 0 {
			prevOffset = 0
		}
		page.PrevCursor = encodeCursor(prevOffset)
	}

	return page
}

func encodeCursor(offset int) string {
	payload := fmt.Sprintf("qs_v1:%d", offset)
	return base64.URLEncoding.EncodeToString([]byte(payload))
}

func decodeCursor(cursor string) (int, error) {
	data, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, err
	}
	s := string(data)
	if !strings.HasPrefix(s, "qs_v1:") {
		return 0, fmt.Errorf("invalid cursor format")
	}
	offsetStr := strings.TrimPrefix(s, "qs_v1:")
	return strconv.Atoi(offsetStr)
}
