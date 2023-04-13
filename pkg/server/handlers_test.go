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