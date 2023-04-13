package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func setupSuggestIndex(s *Server) {
	s.CreateIndex("suggest_idx", engine.DefaultConfig())
	eng, _ := s.GetEngine("suggest_idx")
	eng.Index("1", map[string]string{"body": "search engine technology"})
	eng.Index("2", map[string]string{"body": "server side rendering"})
	eng.Index("3", map[string]string{"body": "service oriented architecture"})
}

func TestSuggest_Basic(t *testing.T) {
	s := newTestServer()
	setupSuggestIndex(s)

	rr := doRequest(s, "GET", "/indexes/suggest_idx/suggest?q=sea")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp SuggestResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Count == 0 {
		t.Error("expected suggestions")
	}
}

func TestSuggest_NoPrefix(t *testing.T) {
	s := newTestServer()
	setupSuggestIndex(s)

	rr := doRequest(s, "GET", "/indexes/suggest_idx/suggest")
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing q, got %d", rr.Code)
	}
}

func TestSuggest_Fuzzy(t *testing.T) {
	s := newTestServer()
	setupSuggestIndex(s)

	rr := doRequest(s, "GET", "/indexes/suggest_idx/suggest?q=sear&fuzzy=true")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestSuggest_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/indexes/nope/suggest?q=test")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestSuggest_WithLimit(t *testing.T) {
	s := newTestServer()
	setupSuggestIndex(s)

	rr := doRequest(s, "GET", "/indexes/suggest_idx/suggest?q=se&limit=2")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	var resp SuggestResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Count > 2 {
		t.Errorf("expected at most 2 suggestions, got %d", resp.Count)
	}
}

func TestSuggest_WrongMethod(t *testing.T) {
	s := newTestServer()
	setupSuggestIndex(s)

	rr := doRequestBody(s, "POST", "/indexes/suggest_idx/suggest", `{}`)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rr.Code)
	}
}