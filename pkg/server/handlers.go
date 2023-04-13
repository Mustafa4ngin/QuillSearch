package server

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

// CreateIndexRequest is the JSON body for POST /indexes.
type CreateIndexRequest struct {
	Name         string  `json:"name"`
	DefaultField string  `json:"default_field,omitempty"`
	MaxResults   int     `json:"max_results,omitempty"`
	ScorerType   string  `json:"scorer_type,omitempty"`
	BM25K1       float64 `json:"bm25_k1,omitempty"`
	BM25B        float64 `json:"bm25_b,omitempty"`
}

// IndexInfo describes a single index.
type IndexInfo struct {
	Name       string `json:"name"`
	DocCount   int    `json:"doc_count"`
	TermCount  int    `json:"term_count"`
	ScorerType string `json:"scorer_type"`
}

// handleIndexesAPI handles POST /indexes (create) and GET /indexes (list).
func (s *Server) handleIndexesAPI(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listIndexes(w, r)
	case http.MethodPost:
		s.createIndexAPI(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) listIndexes(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	infos := make([]IndexInfo, 0, len(s.indexes))
	for name, eng := range s.indexes {
		stats := eng.Stats()
		infos = append(infos, IndexInfo{
			Name:       name,
			DocCount:   stats.DocCount,
			TermCount:  stats.TermCount,
			ScorerType: stats.ScorerType,
		})
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Name < infos[j].Name
	})
	writeJSON(w, http.StatusOK, infos)
}

func (s *Server) createIndexAPI(w http.ResponseWriter, r *http.Request) {
	var req CreateIndexRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	config := engine.DefaultConfig()
	if req.DefaultField != "" {
		config = config.WithDefaultField(req.DefaultField)
	}
	if req.MaxResults > 0 {
		config = config.WithMaxResults(req.MaxResults)
	}
	if req.ScorerType != "" {
		config = config.WithScorer(req.ScorerType)
	}
	if req.BM25K1 > 0 {
		config.BM25K1 = req.BM25K1
	}
	if req.BM25B > 0 {
		config.BM25B = req.BM25B
	}

	if err := s.CreateIndex(req.Name, config); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"status": "created",
		"name":   req.Name,
	})
}

// handleDeleteIndex handles DELETE /indexes/:name.
func (s *Server) handleDeleteIndex(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if err := s.DeleteIndex(name); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "deleted",
		"name":    name,
	})
}

// handleGetIndex handles GET /indexes/:name.
func (s *Server) handleGetIndex(w http.ResponseWriter, r *http.Request, name string) {
	s.mu.RLock()
	eng, ok := s.indexes[name]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "index not found: "+name)
		return
	}

	stats := eng.Stats()
	writeJSON(w, http.StatusOK, IndexInfo{
		Name:       name,
		DocCount:   stats.DocCount,
		TermCount:  stats.TermCount,
		ScorerType: stats.ScorerType,
	})
}