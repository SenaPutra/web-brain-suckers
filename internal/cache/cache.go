package cache

import (
	"brain-sucker-web/internal/catalog"
	"brain-sucker-web/internal/gitlab"
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"
)

type Manager struct {
	gl              gitlab.Client
	project, branch string
	max             int64
	log             *slog.Logger
	mu              sync.RWMutex
	snap            *catalog.CatalogSnapshot
	lastErr         string
	refreshing      bool
	interval        time.Duration
	next            time.Time
}

func New(gl gitlab.Client, project, branch string, max int64, interval time.Duration, log *slog.Logger) *Manager {
	return &Manager{gl: gl, project: project, branch: branch, max: max, interval: interval, log: log}
}
func (m *Manager) Snapshot() *catalog.CatalogSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.snap == nil {
		return nil
	}
	s := *m.snap
	return &s
}
func (m *Manager) Status() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	loaded := m.snap != nil
	sha := ""
	var at time.Time
	n := 0
	if loaded {
		sha = m.snap.CentralCommitSHA
		at = m.snap.RefreshedAt
		n = len(m.snap.Repositories)
	}
	return map[string]any{"loaded": loaded, "central_commit_sha": sha, "last_successful_refresh": at, "last_refresh_error": m.lastErr, "refreshing": m.refreshing, "next_refresh": m.next, "repository_count": n}
}
func (m *Manager) Refresh(ctx context.Context, force bool) error {
	m.mu.Lock()
	if m.refreshing {
		m.mu.Unlock()
		return fmt.Errorf("refresh already running")
	}
	m.refreshing = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.refreshing = false; m.next = time.Now().Add(m.interval); m.mu.Unlock() }()
	head, err := m.gl.GetBranchHead(ctx, m.project, m.branch)
	if err != nil {
		return m.fail(err)
	}
	cur := ""
	m.mu.RLock()
	if m.snap != nil {
		cur = m.snap.CentralCommitSHA
	}
	m.mu.RUnlock()
	if !force && cur == head.ID {
		return nil
	}
	rc, err := m.gl.DownloadRepositoryArchive(ctx, m.project, head.ID, "repositories")
	if err != nil {
		return m.fail(err)
	}
	defer rc.Close()
	snap, err := catalog.ParseArchive(rc, m.max, head.ID)
	if err != nil && err != io.EOF {
		return m.fail(err)
	}
	m.mu.Lock()
	m.snap = &snap
	m.lastErr = ""
	m.mu.Unlock()
	return nil
}
func (m *Manager) fail(err error) error {
	m.mu.Lock()
	m.lastErr = err.Error()
	m.mu.Unlock()
	m.log.Error("The brain tried to feed, but GitLab said no.", "error", err)
	return err
}
func (m *Manager) Start(ctx context.Context) {
	t := time.NewTicker(m.interval)
	go func() {
		defer t.Stop()
		for {
			select {
			case <-t.C:
				_ = m.Refresh(ctx, false)
			case <-ctx.Done():
				return
			}
		}
	}()
}
