package tests

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

func TestStress_ConcurrentIndexing(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	const goroutines = 8
	const docsPerGoroutine = 50

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < docsPerGoroutine; i++ {
				id := fmt.Sprintf("g%d_doc%d", gid, i)
				e.Index(id, map[string]string{
					"body": fmt.Sprintf("goroutine %d document %d about search and indexing", gid, i),
				})
			}
		}(g)
	}
	wg.Wait()

	expected := goroutines * docsPerGoroutine
	if e.DocCount() != expected {
		t.Errorf("expected %d docs, got %d", expected, e.DocCount())
	}
}

func TestStress_ConcurrentSearch(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	// Index some documents first
	for i := 0; i < 200; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document %d about search engine technology and indexing topic %d", i, i%10),
		})
	}

	const goroutines = 10
	queries := []string{"search", "engine", "indexing", "technology", "document"}

	var wg sync.WaitGroup
	errCh := make(chan error, goroutines*len(queries))

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, q := range queries {
				results, err := e.Search(q, 10)
				if err != nil {
					errCh <- fmt.Errorf("search %q: %w", q, err)
					return
				}
				if results == nil {
					errCh <- fmt.Errorf("nil results for %q", q)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}

func TestStress_ConcurrentReadWrite(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	// Pre-index some documents
	for i := 0; i < 50; i++ {
		e.Index(fmt.Sprintf("pre%d", i), map[string]string{
			"body": fmt.Sprintf("pre-existing document %d about search", i),
		})
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 100)

	// Writers
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				id := fmt.Sprintf("w%d_d%d", gid, i)
				if err := e.Index(id, map[string]string{
					"body": fmt.Sprintf("written by goroutine %d item %d search topic", gid, i),
				}); err != nil {
					errCh <- err
					return
				}
			}
		}(g)
	}

	// Readers
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_, err := e.Search("search", 5)
				if err != nil {
					errCh <- err
					return
				}
			}
		}()
	}

	// Deleters
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			e.Delete(fmt.Sprintf("pre%d", i))
		}
	}()

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}

func TestStress_ConcurrentSuggest(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	for i := 0; i < 100; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("search engine server service session serialize database topic %d", i),
		})
	}

	var wg sync.WaitGroup
	prefixes := []string{"sea", "ser", "eng", "dat", "ses"}

	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, p := range prefixes {
				_ = e.Suggest(p, 5)
				_ = e.FuzzySuggest(p, 5)
			}
		}()
	}
	wg.Wait()
}

func TestStress_ConcurrentStats(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	var wg sync.WaitGroup

	// Writer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			e.Index(fmt.Sprintf("d%d", i), map[string]string{"body": "test"})
		}
	}()

	// Stats reader goroutines
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				stats := e.Stats()
				_ = stats.DocCount
				_ = e.DocCount()
				_ = e.Terms()
			}
		}()
	}

	wg.Wait()
}