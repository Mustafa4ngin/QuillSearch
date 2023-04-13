package server

import (
	"net/http"
)

// SuggestResponse holds autocomplete suggestions.
type SuggestResponse struct {
	Suggestions []SuggestItem `json:"suggestions"`
	Count       int           `json:"count"`
}

// SuggestItem represents a single suggestion.
type SuggestItem struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
	Freq  int     `json:"freq"`
}

// handleSuggest handles GET /indexes/:name/suggest?q=prefix&limit=N.
func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request, indexName string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET for suggest")
		return
	}

	s.mu.RLock()
	eng, ok := s.indexes[indexName]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "index not found: "+indexName)
		return
	}

	prefix := r.URL.Query().Get("q")
	if prefix == "" {
		writeError(w, http.StatusBadRequest, "q parameter is required")
		return
	}

	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if n, err := parseInt(limitStr); err == nil && n > 0 {
			limit = n
		}
	}

	fuzzy := r.URL.Query().Get("fuzzy") == "true"

	var items []SuggestItem
	if fuzzy {
		suggestions := eng.FuzzySuggest(prefix, limit)
		items = make([]SuggestItem, len(suggestions))
		for i, s := range suggestions {
			items[i] = SuggestItem{Text: s.Text, Score: s.Score, Freq: s.Freq}
		}
	} else {
		suggestions := eng.Suggest(prefix, limit)
		items = make([]SuggestItem, len(suggestions))
		for i, s := range suggestions {
			items[i] = SuggestItem{Text: s.Text, Score: s.Score, Freq: s.Freq}
		}
	}

	writeJSON(w, http.StatusOK, SuggestResponse{
		Suggestions: items,
		Count:       len(items),
	})
}

func parseInt(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, &parseError{s}
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}

type parseError struct{ s string }

func (e *parseError) Error() string { return "invalid number: " + e.s }