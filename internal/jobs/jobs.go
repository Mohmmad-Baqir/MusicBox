// Package jobs runs downloads in the background and tracks their progress.
// Jobs live in memory, so they do not survive a restart.
package jobs

import (
	"MusicBox/internal/progress"
	"context"
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	Queued    Status = "queued"
	Running   Status = "running"
	Done      Status = "done"
	Failed    Status = "failed"
	Cancelled Status = "cancelled"
)

type File struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// Snapshot is the state of a job at one moment.
type Snapshot struct {
	ID        string `json:"id"`
	Status    Status `json:"status"`
	Total     int    `json:"total"` // 0 until known
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"` // set when the job is done
	Files     []File `json:"files"`
	Error     string `json:"error,omitempty"`
}

type Work func(ctx context.Context, report progress.Reporter) error

type job struct {
	mu       sync.Mutex
	state    Snapshot
	owner    string
	cancel   context.CancelFunc
	finished time.Time
}

func (j *job) Total(n int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.state.Total = n
}

func (j *job) Saved(path string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.state.Files = append(j.state.Files, File{Path: filepath.Dir(path), Name: filepath.Base(path)})
	j.state.Completed = len(j.state.Files)
}

func (j *job) snapshot() Snapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	s := j.state
	s.Files = append([]File{}, s.Files...)
	return s
}

func (j *job) finish(ctx context.Context, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.finished = time.Now()
	switch {
	case err == nil:
		j.state.Status = Done
		j.state.Failed = max(0, j.state.Total-j.state.Completed)
	case ctx.Err() != nil:
		j.state.Status = Cancelled
	default:
		// The details can hold server paths, so they only go to the log.
		log.Printf("Job %s failed: %v", j.state.ID, err)
		j.state.Status = Failed
		j.state.Error = "Download failed"
	}
}

type Manager struct {
	mu    sync.Mutex
	jobs  map[string]*job
	slots chan struct{}
}

// NewManager runs at most maxRunning jobs at once; the rest wait in a queue.
func NewManager(maxRunning int) *Manager {
	return &Manager{jobs: make(map[string]*job), slots: make(chan struct{}, maxRunning)}
}

// Start queues work for owner and returns immediately.
func (m *Manager) Start(owner string, work Work) Snapshot {
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{owner: owner, cancel: cancel, state: Snapshot{ID: uuid.New().String(), Status: Queued}}
	m.mu.Lock()
	m.jobs[j.state.ID] = j
	m.mu.Unlock()
	snapshot := j.snapshot()

	go func() {
		defer cancel()
		select {
		case m.slots <- struct{}{}:
			defer func() { <-m.slots }()
		case <-ctx.Done():
			j.finish(ctx, ctx.Err())
			return
		}
		j.mu.Lock()
		j.state.Status = Running
		j.mu.Unlock()
		j.finish(ctx, work(ctx, j))
	}()
	return snapshot
}

func (m *Manager) find(owner, id string) *job {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.jobs[id]; j != nil && j.owner == owner {
		return j
	}
	return nil
}

// Get returns a job, if owner has one with that ID.
func (m *Manager) Get(owner, id string) (Snapshot, bool) {
	j := m.find(owner, id)
	if j == nil {
		return Snapshot{}, false
	}
	return j.snapshot(), true
}

// Cancel asks a job to stop. Songs already saved are kept.
func (m *Manager) Cancel(owner, id string) bool {
	j := m.find(owner, id)
	if j == nil {
		return false
	}
	j.cancel()
	return true
}

// StartCleaner forgets jobs that finished longer than keep ago. Files are left alone.
func (m *Manager) StartCleaner(interval, keep time.Duration) {
	go func() {
		for range time.Tick(interval) {
			m.clean(keep)
		}
	}()
}

func (m *Manager) clean(keep time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, j := range m.jobs {
		j.mu.Lock()
		expired := !j.finished.IsZero() && time.Since(j.finished) >= keep
		j.mu.Unlock()
		if expired {
			delete(m.jobs, id)
		}
	}
}
