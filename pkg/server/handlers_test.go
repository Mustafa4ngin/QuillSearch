package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func doRequestBody(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return rr
}

func TestHandlers_CreateIndex(t *testing.T) {
	s := newTestServer()
	body := `{"name":"articles","default_field":"body"}`
	rr := doRequestBody(s, "POST", "/indexes", body)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", rr.Code, rr.Body.String())
	}

	_, ok := s.GetEngine("articles")
	if !ok {
		t.Error("expected articles index to exist")
	}
}

func TestHandlers_CreateIndex_NoName(t *testing.T) {
	s := newTestServer()
	rr := doRequestBody(s, "POST", "/indexes", `{}`)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing name, got %d", rr.Code)
	}
}

func TestHandlers_CreateIndex_Duplicate(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("dup", engine.DefaultConfig())
	rr := doRequestBody(s, "POST", "/indexes", `{"name":"dup"}`)
	if rr.Code != http.StatusConflict {
		t.Errorf("expected 409 for duplicate, got %d", rr.Code)
	}
}

func TestHandlers_ListIndexes(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("alpha", engine.DefaultConfig())
	s.CreateIndex("beta", engine.DefaultConfig())

	rr := doRequest(s, "GET", "/indexes")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var infos []IndexInfo
	json.NewDecoder(rr.Body).Decode(&infos)
	if len(infos) != 2 {
		t.Errorf("expected 2 indexes, got %d", len(infos))
	}
}

func TestHandlers_GetIndex(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("test", engine.DefaultConfig())

	rr := doRequest(s, "GET", "/indexes/test")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	var info IndexInfo
	json.NewDecoder(rr.Body).Decode(&info)
	if info.Name != "test" {
		t.Errorf("expected name 'test', got %q", info.Name)
	}
}

func TestHandlers_GetIndex_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/indexes/nope")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestHandlers_DeleteIndex(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("del", engine.DefaultConfig())

	rr := doRequest(s, "DELETE", "/indexes/del")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	_, ok := s.GetEngine("del")
	if ok {
		t.Error("expected index to be deleted")
	}
}

func TestHandlers_DeleteIndex_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "DELETE", "/indexes/nope")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestHandlers_IndexDocument(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("docs", engine.DefaultConfig())

	body := `{"id":"doc1","fields":{"body":"hello world search engine"}}`
	rr := doRequestBody(s, "POST", "/indexes/docs/docs", body)
	if rr.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", rr.Code, rr.Body.String())
	}

	eng, _ := s.GetEngine("docs")
	if eng.DocCount() != 1 {
		t.Errorf("expected 1 doc, got %d", eng.DocCount())
	}
}

func TestHandlers_IndexDocument_MissingID(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("docs", engine.DefaultConfig())

	rr := doRequestBody(s, "POST", "/indexes/docs/docs", `{"fields":{"body":"test"}}`)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing ID, got %d", rr.Code)
	}
}

func TestHandlers_IndexDocument_NoIndex(t *testing.T) {
	s := newTestServer()
	rr := doRequestBody(s, "POST", "/indexes/nope/docs", `{"id":"d1","fields":{"body":"test"}}`)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404 for missing index, got %d", rr.Code)
	}
}

func TestHandlers_DeleteDocument(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("docs", engine.DefaultConfig())
	eng, _ := s.GetEngine("docs")
	eng.Index("doc1", map[string]string{"body": "hello"})

	rr := doRequest(s, "DELETE", "/indexes/docs/docs/doc1")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if eng.DocCount() != 0 {
		t.Errorf("expected 0 docs after delete, got %d", eng.DocCount())
	}
}

func TestHandlers_DeleteDocument_NotFound(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("docs", engine.DefaultConfig())
	rr := doRequest(s, "DELETE", "/indexes/docs/docs/nope")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestHandlers_HealthWithDocs(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("h1", engine.DefaultConfig())
	eng, _ := s.GetEngine("h1")
	eng.Index("d1", map[string]string{"body": "test"})

	rr := doRequest(s, "GET", "/health")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp HealthResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Status != "ok" {
		t.Errorf("expected status ok, got %q", resp.Status)
	}
	if resp.IndexCount != 1 {
		t.Errorf("expected 1 index, got %d", resp.IndexCount)
	}
	if resp.TotalDocs != 1 {
		t.Errorf("expected 1 doc, got %d", resp.TotalDocs)
	}
	if resp.Uptime == "" {
		t.Error("expected non-empty uptime")
	}
}

func TestHandlers_IndexStats(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("stats_test", engine.DefaultConfig())
	eng, _ := s.GetEngine("stats_test")
	eng.Index("d1", map[string]string{"body": "hello world"})
	eng.Index("d2", map[string]string{"body": "search engine"})

	rr := doRequest(s, "GET", "/indexes/stats_test/stats")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp IndexStatsResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Name != "stats_test" {
		t.Errorf("expected name 'stats_test', got %q", resp.Name)
	}
	if resp.DocCount != 2 {
		t.Errorf("expected 2 docs, got %d", resp.DocCount)
	}
	if resp.TermCount == 0 {
		t.Error("expected non-zero term count")
	}
}

func TestHandlers_IndexStats_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/indexes/nope/stats")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestHandlers_UpdateDocument(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("docs", engine.DefaultConfig())
	eng, _ := s.GetEngine("docs")
	eng.Index("doc1", map[string]string{"body": "original"})

	rr := doRequestBody(s, "PUT", "/indexes/docs/docs/doc1", `{"fields":{"body":"updated"}}`)
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}