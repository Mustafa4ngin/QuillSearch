package server

import (
	"encoding/json"
	"net/http"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// SearchRequest is the JSON body for POST /indexes/:name/search.
type SearchRequest struct {
	Query      string             `json:"query"`
	MaxResults int                `json:"max_results,omitempty"`
	Fields     map[string]float64 `json:"fields,omitempty"` // multi-field with boosts
}

// SearchHit represents a single search result in the API response.
type SearchHit struct {
	DocID     string              `json:"doc_id"`
	Score     float64             `json:"score"`
	Fields    map[string]string   `json:"fields,omitempty"`
	Fragments map[string][]string `json:"fragments,omitempty"`
}

// SearchResponse is the API response for search queries.
type SearchResponse struct {
	Hits     []SearchHit `json:"hits"`
	Total    int         `json:"total"`
	MaxScore float64     `json:"max_score"`
	QueryMS  int64       `json:"query_ms"`
}

// handleSearch handles POST /indexes/:name/search.
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request, indexName string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST for search")
		return
	}

	s.mu.RLock()
	eng, ok := s.indexes[indexName]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "index not found: "+indexName)
		return
	}

	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}

	maxResults := req.MaxResults
	if maxResults <= 0 {
		maxResults = 10
	}

	var resp SearchResponse

	if len(req.Fields) > 0 {
		// Multi-field search
		results, err := eng.MultiFieldSearch(req.Query, req.Fields, maxResults)
		if err != nil {
			writeError(w, http.StatusBadRequest, "search error: "+err.Error())
			return
		}
		resp = buildSearchResponse(results)
	} else {
		// Standard single-field search
		results, err := eng.Search(req.Query, maxResults)
		if err != nil {
			writeError(w, http.StatusBadRequest, "search error: "+err.Error())
			return
		}
		resp = buildSearchResponse(results)
	}

	writeJSON(w, http.StatusOK, resp)
}

func buildSearchResponse(results *document.SearchResults) SearchResponse {
	hits := make([]SearchHit, len(results.Hits))
	for i, h := range results.Hits {
		hits[i] = SearchHit{
			DocID:     h.DocID,
			Score:     h.Score,
			Fields:    h.Fields,
			Fragments: h.Fragments,
		}
	}
	return SearchResponse{
		Hits:     hits,
		Total:    results.Total,
		MaxScore: results.MaxScore,
		QueryMS:  results.QueryMS,
	}
}