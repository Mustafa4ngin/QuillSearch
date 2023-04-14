package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func TestBulk_Basic(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("bulk_test", engine.DefaultConfig())

	ndjson := `{"id":"d1","fields":{"body":"hello world"}}
{"id":"d2","fields":{"body":"search engine"}}
{"id":"d3","fields":{"body":"full text search"}}`

	rr := doRequestBody(s, "POST", "/indexes/bulk_test/bulk", ndjson)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp BulkResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Indexed != 3 {
		t.Errorf("expected 3 indexed, got %d", resp.Indexed)
	}
	if resp.Failed != 0 {
		t.Errorf("expected 0 failed, got %d", resp.Failed)
	}

	eng, _ := s.GetEngine("bulk_test")
	if eng.DocCount() != 3 {
		t.Errorf("expected 3 docs, got %d", eng.DocCount())
	}
}

func TestBulk_MixedErrors(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("bulk_mix", engine.DefaultConfig())

	ndjson := `{"id":"ok1","fields":{"body":"good doc"}}
{invalid json}
{"id":"","fields":{"body":"no id"}}
{"id":"ok2","fields":{"body":"another good doc"}}`

	rr := doRequestBody(s, "POST", "/indexes/bulk_mix/bulk", ndjson)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp BulkResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Indexed != 2 {
		t.Errorf("expected 2 indexed, got %d", resp.Indexed)
	}
	if resp.Failed != 2 {
		t.Errorf("expected 2 failed, got %d", resp.Failed)
	}
	if len(resp.Errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(resp.Errors))
	}
}

func TestBulk_Empty(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("bulk_empty", engine.DefaultConfig())

	rr := doRequestBody(s, "POST", "/indexes/bulk_empty/bulk", "")
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for empty body, got %d", rr.Code)
	}
}

func TestBulk_NotFound(t *testing.T) {
	s := newTestServer()
	rr := doRequestBody(s, "POST", "/indexes/nope/bulk", `{"id":"d1","fields":{"body":"x"}}`)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestBulk_WrongMethod(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("bulk_m", engine.DefaultConfig())

	rr := doRequest(s, "GET", "/indexes/bulk_m/bulk")
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rr.Code)
	}
}

func TestBulk_MissingFields(t *testing.T) {
	s := newTestServer()
	s.CreateIndex("bulk_nf", engine.DefaultConfig())

	ndjson := `{"id":"d1","fields":{}}
{"id":"d2"}`

	rr := doRequestBody(s, "POST", "/indexes/bulk_nf/bulk", ndjson)
	var resp BulkResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.Failed != 2 {
		t.Errorf("expected 2 failed, got %d", resp.Failed)
	}
}