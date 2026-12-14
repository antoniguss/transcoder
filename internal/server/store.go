package server

import (
	"context"
	"errors"
	"sync"

	"github.com/antoniguss/transcoder/main/internal/transcode"
)

type JobStore interface {
	AddJob(ctx context.Context, job Job) error
	SetProgress(ctx context.Context, id JobID, progress transcode.Progress) error
	SetState(ctx context.Context, id JobID, state JobState) error
	Get(ctx context.Context, id JobID) (Job, bool)
}

var ErrJobNotFound = errors.New("job not found")

type MemoryStore struct {
	mu   sync.Mutex
	jobs map[JobID]Job
}

func NewJobStore() *MemoryStore {
	return &MemoryStore{jobs: make(map[JobID]Job)}
}

func (store *MemoryStore) SetProgress(ctx context.Context, id JobID, progress transcode.Progress) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	job, has := store.jobs[id]

	if !has {
		return ErrJobNotFound
	}

	job.Progress = progress
	store.jobs[id] = job

	return nil
}

func (store *MemoryStore) Get(ctx context.Context, id JobID) (Job, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	val, has := store.jobs[id]
	return val, has
}

func (store *MemoryStore) SetState(ctx context.Context, id JobID, state JobState) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	job, has := store.jobs[id]
	if !has {
		return errors.New("job not found")
	}

	job.State = state
	store.jobs[id] = job
	return nil
}

func (store *MemoryStore) AddJob(ctx context.Context, job Job) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if _, has := store.jobs[job.ID]; has {
		return errors.New("duplicate job")
	}
	store.jobs[job.ID] = job
	return nil
}
