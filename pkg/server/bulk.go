package server

import (
	"bufio"
	"encoding/json"
	"net/http"
)

// BulkResponse holds the result of a bulk import operation.
type BulkResponse struct {
	Indexed int      `json:"indexed"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
}

// handleBulk handles POST /indexes/:name/bulk.
// Accepts NDJSON (newline-delimited JSON) where each line is a document.
// Format: {"id":"doc1","fields":{"body":"..."}}
func (s *Server) handleBulk(w http.ResponseWriter, r *http.Request, indexName string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST for bulk import")
		return
	}

	s.mu.RLock()
	eng, ok := s.indexes[indexName]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "index not found: "+indexName)
		return
	}

	scanner := bufio.NewScanner(r.Body)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	var indexed, failed int
	var errors []string

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var doc DocumentRequest
		if err := json.Unmarshal(line, &doc); err != nil {
			failed++
			if len(errors) < 100 {
				errors = append(errors, lineError(lineNum, "invalid JSON: "+err.Error()))
			}
			continue
		}

		if doc.ID == "" {
			failed++
			if len(errors) < 100 {
				errors = append(errors, lineError(lineNum, "missing id"))
			}
			continue
		}

		if len(doc.Fields) == 0 {
			failed++
			if len(errors) < 100 {
				errors = append(errors, lineError(lineNum, "missing fields"))
			}
			continue
		}

		if err := eng.Index(doc.ID, doc.Fields); err != nil {
			failed++
			if len(errors) < 100 {
				errors = append(errors, lineError(lineNum, err.Error()))
			}
			continue
		}

		indexed++
	}

	if err := scanner.Err(); err != nil {
		failed++
		errors = append(errors, "scanner error: "+err.Error())
	}

	status := http.StatusOK
	if failed > 0 && indexed == 0 {
		status = http.StatusBadRequest
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(BulkResponse{
		Indexed: indexed,
		Failed:  failed,
		Errors:  errors,
	})
}

func lineError(line int, msg string) string {
	buf := make([]byte, 0, 32+len(msg))
	buf = append(buf, "line "...)
	buf = appendInt(buf, line)
	buf = append(buf, ": "...)
	buf = append(buf, msg...)
	return string(buf)
}

func appendInt(buf []byte, n int) []byte {
	if n == 0 {
		return append(buf, '0')
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return append(buf, digits[i:]...)
}