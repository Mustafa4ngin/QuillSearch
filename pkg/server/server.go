package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

// Server is the QuillSearch HTTP API server. It manages multiple named
// indexes and provides RESTful endpoints for indexing, searching, and
// administration. Uses only stdlib net/http.
type Server struct {
	mu      sync.RWMutex
	indexes map[string]*engine.Engine
	configs map[string]engine.Config
	mux     *http.ServeMux
	server  *http.Server
	started time.Time
}

// Config holds server configuration.
type Config struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DefaultConfig returns server config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Addr:         ":8080",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
}

// New creates a new server instance.
func New(config Config) *Server {
	s := &Server{
		indexes: make(map[string]*engine.Engine),
		configs: make(map[string]engine.Config),
		mux:     http.NewServeMux(),
		started: time.Now(),
	}

	s.server = &http.Server{
		Addr:         config.Addr,
		Handler:      s.middleware(s.mux),
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	}

	s.registerRoutes()
	return s
}

// registerRoutes sets up the URL routing table.
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/", s.handleRoot)
}

// Start begins listening for HTTP requests (blocks until server closes).
func (s *Server) Start() error {
	log.Printf("QuillSearch server starting on %s", s.server.Addr)
	return s.server.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	for _, eng := range s.indexes {
		eng.Close()
	}
	s.mu.Unlock()
	return s.server.Shutdown(ctx)
}

// Handler returns the server's HTTP handler (for testing).
func (s *Server) Handler() http.Handler {
	return s.middleware(s.mux)
}

// GetEngine returns the engine for the named index, if it exists.
func (s *Server) GetEngine(name string) (*engine.Engine, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	eng, ok := s.indexes[name]
	return eng, ok
}

// CreateIndex creates a new named index with the given config.
func (s *Server) CreateIndex(name string, config engine.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.indexes[name]; exists {
		return fmt.Errorf("index %q already exists", name)
	}

	eng := engine.New(config)
	s.indexes[name] = eng
	s.configs[name] = config
	return nil
}

// DeleteIndex removes a named index.
func (s *Server) DeleteIndex(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	eng, exists := s.indexes[name]
	if !exists {
		return fmt.Errorf("index %q not found", name)
	}

	eng.Close()
	delete(s.indexes, name)
	delete(s.configs, name)
	return nil
}

// IndexNames returns all index names.
func (s *Server) IndexNames() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	names := make([]string, 0, len(s.indexes))
	for name := range s.indexes {
		names = append(names, name)
	}
	return names
}

// middleware applies common middleware to all requests.
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Content-Type
		w.Header().Set("Content-Type", "application/json")

		// Recover from panics
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("PANIC: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()

		// Logging
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.statusCode, time.Since(start))
	})
}

// handleRoot serves the API info endpoint.
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		s.routeRequest(w, r)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"name":    "QuillSearch",
		"version": "1.0.0",
		"status":  "running",
		"uptime":  time.Since(s.started).String(),
	})
}

// routeRequest dispatches requests based on URL path segments.
func (s *Server) routeRequest(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	// Dispatch routes
	switch {
	case len(parts) == 1 && parts[0] == "health":
		s.handleHealth(w, r)
	case len(parts) == 1 && parts[0] == "indexes":
		s.handleIndexesAPI(w, r)
	case len(parts) >= 2 && parts[0] == "indexes":
		s.handleIndexRoute(w, r, parts[1], parts[2:])
	default:
		writeError(w, http.StatusNotFound, "endpoint not found")
	}
}

// HealthResponse holds the health check response.
type HealthResponse struct {
	Status     string `json:"status"`
	Uptime     string `json:"uptime"`
	IndexCount int    `json:"index_count"`
	TotalDocs  int    `json:"total_docs"`
}

// IndexStatsResponse holds stats for a single index.
type IndexStatsResponse struct {
	Name            string `json:"name"`
	DocCount        int    `json:"doc_count"`
	TermCount       int    `json:"term_count"`
	SuggestionCount int    `json:"suggestion_count"`
	ScorerType      string `json:"scorer_type"`
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	totalDocs := 0
	for _, eng := range s.indexes {
		totalDocs += eng.DocCount()
	}
	indexCount := len(s.indexes)
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, HealthResponse{
		Status:     "ok",
		Uptime:     time.Since(s.started).String(),
		IndexCount: indexCount,
		TotalDocs:  totalDocs,
	})
}

// handleIndexStats handles GET /indexes/:name/stats.
func (s *Server) handleIndexStats(w http.ResponseWriter, r *http.Request, indexName string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET for stats")
		return
	}

	s.mu.RLock()
	eng, ok := s.indexes[indexName]
	s.mu.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "index not found: "+indexName)
		return
	}

	stats := eng.Stats()
	writeJSON(w, http.StatusOK, IndexStatsResponse{
		Name:            indexName,
		DocCount:        stats.DocCount,
		TermCount:       stats.TermCount,
		SuggestionCount: stats.SuggestionCount,
		ScorerType:      stats.ScorerType,
	})
}

func (s *Server) handleIndexRoute(w http.ResponseWriter, r *http.Request, indexName string, remaining []string) {
	if len(remaining) == 0 {
		switch r.Method {
		case http.MethodGet:
			s.handleGetIndex(w, r, indexName)
		case http.MethodDelete:
			s.handleDeleteIndex(w, r, indexName)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	switch remaining[0] {
	case "docs":
		docID := ""
		if len(remaining) > 1 {
			docID = remaining[1]
		}
		s.handleDocuments(w, r, indexName, docID)
	case "search":
		s.handleSearch(w, r, indexName)
	case "suggest":
		s.handleSuggest(w, r, indexName)
	case "bulk":
		s.handleBulk(w, r, indexName)
	case "stats":
		s.handleIndexStats(w, r, indexName)
	default:
		writeError(w, http.StatusNotFound, "endpoint not found")
	}
}

// --- Response helpers ---

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

type apiError struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(apiError{Error: msg})
}