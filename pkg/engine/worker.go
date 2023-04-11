package engine

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// IndexJob represents a single document indexing job for the worker pool.
type IndexJob struct {
	ID     string
	Fields map[string]string
}

// IndexResult holds the outcome of processing a single IndexJob.
type IndexResult struct {
	ID  string
	Err error
}

// IndexWorkerPool distributes document indexing across multiple goroutines
// to achieve higher throughput. Documents are processed concurrently, each
// goroutine acquiring the engine lock independently to index a document.
type IndexWorkerPool struct {
	engine     *Engine
	numWorkers int
	jobs       chan IndexJob
	results    chan IndexResult
	wg         sync.WaitGroup
	running    atomic.Bool
	indexed    atomic.Int64
	failed     atomic.Int64
	mu         sync.Mutex
	errors     []IndexResult
}

// NewIndexWorkerPool creates a worker pool with the given number of goroutines.
// Workers are not started until Start() is called.
func NewIndexWorkerPool(engine *Engine, numWorkers int) *IndexWorkerPool {
	if numWorkers <= 0 {
		numWorkers = 4
	}
	return &IndexWorkerPool{
		engine:     engine,
		numWorkers: numWorkers,
		jobs:       make(chan IndexJob, numWorkers*32),
		results:    make(chan IndexResult, numWorkers*32),
	}
}

// Start launches the worker goroutines. It is safe to call Start only once;
// subsequent calls are no-ops.
func (wp *IndexWorkerPool) Start() {
	if wp.running.Swap(true) {
		return // already running
	}

	for i := 0; i < wp.numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

// Submit enqueues a document indexing job. The caller must have called Start
// first. Submit blocks if the internal job buffer is full.
func (wp *IndexWorkerPool) Submit(id string, fields map[string]string) {
	wp.jobs <- IndexJob{ID: id, Fields: fields}
}

// SubmitBatch enqueues multiple indexing jobs at once.
func (wp *IndexWorkerPool) SubmitBatch(jobs []IndexJob) {
	for _, j := range jobs {
		wp.jobs <- j
	}
}

// Wait signals that no more jobs will be submitted and waits for all
// in-flight jobs to complete. Returns the total number of successfully
// indexed documents and any errors encountered.
func (wp *IndexWorkerPool) Wait() (int64, []IndexResult) {
	close(wp.jobs)
	wp.wg.Wait()
	wp.running.Store(false)

	wp.mu.Lock()
	errs := make([]IndexResult, len(wp.errors))
	copy(errs, wp.errors)
	wp.mu.Unlock()

	return wp.indexed.Load(), errs
}

// IndexedCount returns the current number of successfully indexed documents.
func (wp *IndexWorkerPool) IndexedCount() int64 {
	return wp.indexed.Load()
}

// FailedCount returns the current number of failed index operations.
func (wp *IndexWorkerPool) FailedCount() int64 {
	return wp.failed.Load()
}

// DrainResults reads all buffered results from the results channel.
func (wp *IndexWorkerPool) DrainResults() []IndexResult {
	var out []IndexResult
	for {
		select {
		case r, ok := <-wp.results:
			if !ok {
				return out
			}
			out = append(out, r)
		default:
			return out
		}
	}
}

func (wp *IndexWorkerPool) worker(id int) {
	defer wp.wg.Done()

	for job := range wp.jobs {
		err := wp.engine.Index(job.ID, job.Fields)
		result := IndexResult{ID: job.ID, Err: err}

		if err != nil {
			wp.failed.Add(1)
			wp.mu.Lock()
			wp.errors = append(wp.errors, result)
			wp.mu.Unlock()
		} else {
			wp.indexed.Add(1)
		}

		// Non-blocking send to results channel
		select {
		case wp.results <- result:
		default:
		}
	}
}

// IndexConcurrent is a convenience function that indexes a slice of documents
// using a worker pool and returns the count of successful operations and errors.
func (e *Engine) IndexConcurrent(docs []IndexJob, numWorkers int) (int64, []IndexResult) {
	if len(docs) == 0 {
		return 0, nil
	}
	if numWorkers <= 0 {
		numWorkers = 4
	}
	if numWorkers > len(docs) {
		numWorkers = len(docs)
	}

	wp := NewIndexWorkerPool(e, numWorkers)
	wp.Start()

	for _, doc := range docs {
		wp.Submit(doc.ID, doc.Fields)
	}

	return wp.Wait()
}

// IndexWorkerPoolStats holds runtime statistics for the worker pool.
type IndexWorkerPoolStats struct {
	Workers  int
	Indexed  int64
	Failed   int64
	Running  bool
}

// Stats returns the current worker pool statistics.
func (wp *IndexWorkerPool) Stats() IndexWorkerPoolStats {
	return IndexWorkerPoolStats{
		Workers: wp.numWorkers,
		Indexed: wp.indexed.Load(),
		Failed:  wp.failed.Load(),
		Running: wp.running.Load(),
	}
}

// String returns a human-readable summary of the worker pool stats.
func (s IndexWorkerPoolStats) String() string {
	return fmt.Sprintf("WorkerPool(workers=%d, indexed=%d, failed=%d, running=%v)",
		s.Workers, s.Indexed, s.Failed, s.Running)
}