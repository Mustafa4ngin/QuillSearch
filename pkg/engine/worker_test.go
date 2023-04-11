package engine

import (
	"fmt"
	"sync"
	"testing"
)

func TestWorkerPool_Basic(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	wp := NewIndexWorkerPool(e, 2)
	wp.Start()

	for i := 0; i < 20; i++ {
		wp.Submit(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document number %d about testing", i),
		})
	}

	indexed, errs := wp.Wait()
	if indexed != 20 {
		t.Errorf("expected 20 indexed, got %d", indexed)
	}
	if len(errs) != 0 {
		t.Errorf("expected 0 errors, got %d", len(errs))
	}
	if e.DocCount() != 20 {
		t.Errorf("expected 20 docs in engine, got %d", e.DocCount())
	}
}

func TestWorkerPool_SubmitBatch(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	jobs := make([]IndexJob, 15)
	for i := range jobs {
		jobs[i] = IndexJob{
			ID:     fmt.Sprintf("batch%d", i),
			Fields: map[string]string{"body": fmt.Sprintf("batch item %d", i)},
		}
	}

	wp := NewIndexWorkerPool(e, 3)
	wp.Start()
	wp.SubmitBatch(jobs)
	indexed, _ := wp.Wait()

	if indexed != 15 {
		t.Errorf("expected 15 indexed, got %d", indexed)
	}
}

func TestWorkerPool_IndexConcurrent(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	docs := make([]IndexJob, 50)
	for i := range docs {
		docs[i] = IndexJob{
			ID:     fmt.Sprintf("conc%d", i),
			Fields: map[string]string{"body": fmt.Sprintf("concurrent document %d with search content", i)},
		}
	}

	indexed, errs := e.IndexConcurrent(docs, 4)
	if indexed != 50 {
		t.Errorf("expected 50 indexed, got %d", indexed)
	}
	if len(errs) != 0 {
		t.Errorf("expected 0 errors, got %d", len(errs))
	}

	results, err := e.Search("concurrent", 10)
	if err != nil {
		t.Fatal(err)
	}
	if results.Total == 0 {
		t.Error("expected search results after concurrent indexing")
	}
}

func TestWorkerPool_Stats(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	wp := NewIndexWorkerPool(e, 2)
	stats := wp.Stats()
	if stats.Running {
		t.Error("expected not running before Start")
	}
	if stats.Workers != 2 {
		t.Errorf("expected 2 workers, got %d", stats.Workers)
	}

	wp.Start()
	wp.Submit("s1", map[string]string{"body": "stats test"})
	indexed, _ := wp.Wait()

	if indexed != 1 {
		t.Errorf("expected 1 indexed, got %d", indexed)
	}

	finalStats := wp.Stats()
	if finalStats.Indexed != 1 {
		t.Errorf("expected stats.Indexed=1, got %d", finalStats.Indexed)
	}
	str := finalStats.String()
	if str == "" {
		t.Error("expected non-empty stats string")
	}
}

func TestWorkerPool_DefaultWorkers(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	wp := NewIndexWorkerPool(e, 0) // should default to 4
	if wp.numWorkers != 4 {
		t.Errorf("expected default 4 workers, got %d", wp.numWorkers)
	}
}

func TestWorkerPool_ConcurrentSubmit(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	wp := NewIndexWorkerPool(e, 4)
	wp.Start()

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				wp.Submit(
					fmt.Sprintf("g%d_d%d", gid, i),
					map[string]string{"body": fmt.Sprintf("goroutine %d doc %d", gid, i)},
				)
			}
		}(g)
	}
	wg.Wait()

	indexed, errs := wp.Wait()
	if indexed != 40 {
		t.Errorf("expected 40 indexed from concurrent submit, got %d", indexed)
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %d", len(errs))
	}
}

func TestWorkerPool_EmptyBatch(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	indexed, errs := e.IndexConcurrent(nil, 4)
	if indexed != 0 {
		t.Errorf("expected 0 indexed for empty batch, got %d", indexed)
	}
	if errs != nil {
		t.Errorf("expected nil errors for empty batch")
	}
}