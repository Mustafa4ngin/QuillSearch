package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func newTestServer() *Server {
	return New(DefaultConfig())
}

func doRequest(s *Server, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return rr
}

func TestServer_Root(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/")

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["name"] != "QuillSearch" {
		t.Errorf("expected QuillSearch, got %v", resp["name"])
	}
}

func TestServer_CORS(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "OPTIONS", "/")

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for OPTIONS, got %d", rr.Code)
	}
	if rr.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS header")
	}
}

func TestServer_CreateIndex(t *testing.T) {
	s := newTestServer()
	err := s.CreateIndex("test", engine.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	eng, ok := s.GetEngine("test")
	if !ok || eng == nil {
		t.Error("expected engine after create")
	}

	names := s.IndexNames()
	if len(names) != 1 || names[0] != "test" {
		t.Errorf("unexpected index names: %v", names)
	}
}

func TestServer_CreateDuplicate(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("dup", engine.DefaultConfig())
	err := s.CreateIndex("dup", engine.DefaultConfig())
	if err == nil {
		t.Error("expected error for duplicate index")
	}
}

func TestServer_DeleteIndex(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("del", engine.DefaultConfig())
	err := s.DeleteIndex("del")
	if err != nil {
		t.Fatal(err)
	}
	_, ok := s.GetEngine("del")
	if ok {
		t.Error("expected engine to be deleted")
	}
}

func TestServer_DeleteNonExistent(t *testing.T) {
	s := newTestServer()
	err := s.DeleteIndex("nope")
	if err == nil {
		t.Error("expected error deleting non-existent index")
	}
}

func TestServer_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/nonexistent")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestServer_Health(t *testing.T) {
	s := newTestServer()
	rr := doRequest(s, "GET", "/health")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}