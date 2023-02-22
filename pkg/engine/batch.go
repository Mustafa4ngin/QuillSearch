package engine

import "sync"

// BatchIndexer allows efficient bulk indexing of documents.
type BatchIndexer struct {
	engine *Engine
	mu     sync.Mutex
	count  int
	errors []error
}

// NewBatchIndexer creates a batch indexer for the given engine.
func NewBatchIndexer(engine *Engine) *BatchIndexer {
	return &BatchIndexer{engine: engine}
}

// Add queues a document for indexing.
func (b *BatchIndexer) Add(id string, fields map[string]string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	err := b.engine.Index(id, fields)
	if err != nil {
		b.errors = append(b.errors, err)
	} else {
		b.count++
	}
}

// Count returns the number of successfully indexed documents.
func (b *BatchIndexer) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.count
}

// Errors returns any indexing errors that occurred.
func (b *BatchIndexer) Errors() []error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.errors
}

// IndexBatch is a convenience function for indexing a batch of documents.
func (e *Engine) IndexBatch(docs []struct {
	ID     string
	Fields map[string]string
}) (int, []error) {
	var errors []error
	count := 0
	for _, doc := range docs {
		err := e.Index(doc.ID, doc.Fields)
		if err != nil {
			errors = append(errors, err)
		} else {
			count++
		}
	}
	return count, errors
}