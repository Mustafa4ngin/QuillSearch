package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func setupSearchIndex(s *Server) {
	s.CreateIndex("articles", engine.DefaultConfig())
	eng, _ := s.GetEngine("articles")
	eng.Index("1", map[string]string{"title": "Search Engines", "body": "Full text search technology"})
	eng.Index("2", map[string]string{"title": "Database Design", "body": "How to design databases"})
	eng.Index("3", map[string]string{"title": "Go Programming", "body": "Search patterns in Go"})
}

func TestSearch_Basic(t *testing.T) {
	s := newTestServer()
	setupSearchIndex(s)

	body := `{"query":"search","max_results":10}`
	rr := doRequestBody(s, "POST", "/indexes/articles/search", body)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp SearchResponse
	json.NewDecoder(rr.Body).Decode(&resp)

	if resp.Total == 0 {
		t.Error("expected search results")
	}
	if len(resp.Hits) == 0 {
		t.Error("expected hits")
	}
	if resp.QueryMS < 0 {
		t.Error("expected non-negative query time")
	}
}

func TestSearch_EmptyQuery(t *testing.T) {
	s := newTestServer()
	setupSearchIndex(s)

	rr := doRequestBody(s, "POST", "/indexes/articles/search", `{"query":""}`)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty query, got %d", rr.Code)
	}
}

func TestSearch_IndexNotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequestBody(s, "POST", "/indexes/nope/search", `{"query":"test"}`)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestSearch_InvalidJSON(t *testing.T) {
	s := newTestServer()
	setupSearchIndex(s)

	rr := doRequestBody(s, "POST", "/indexes/articles/search", `{invalid`)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestSearch_WrongMethod(t *testing.T) {
	s := newTestServer()
	setupSearchIndex(s)

	rr := doRequest(s, "GET", "/indexes/articles/search")
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rr.Code)
	}
}

func TestSearch_MultiField(t *testing.T) {
	s := newTestServer()
	setupSearchIndex(s)

	body := `{"query":"search","fields":{"title":2.0,"body":1.0}}`
	rr := doRequestBody(s, "POST", "/indexes/articles/search", body)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp SearchResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if len(resp.Hits) == 0 {
		t.Error("expected multi-field search results")
	}
}