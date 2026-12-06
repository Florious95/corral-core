package agyname

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/agentmirror/agentmirror/internal/discovery"
	"github.com/agentmirror/agentmirror/internal/nodeprobe"
)

const activityBudget = 200 * time.Millisecond
const activityShareWindow = 500 * time.Millisecond

// Activity derives only from an unambiguous native binding. An empty UUID can
// mean a confirmed, pristine agy; absence from the map means no such evidence.
type activityBinding struct {
	proc       procKey
	root, uuid string
}

type activityRoot struct {
	generation uint64
	bound      map[procKey]string
}

type activitySample struct {
	root    *activityRoot
	started time.Time
	done    chan struct{}
	values  map[string]string
	valid   bool
}

type activityCache struct {
	read    func(context.Context, string, []string) (map[string]string, error)
	mu      sync.Mutex
	samples map[string]*activitySample
}

// Project reads both axes from one binding publication. DB work runs only in
// existing catalog scans, never in the kqueue actor and never triggering it.
func (s *Service) Project(ctx context.Context, panes []discovery.Pane, observations map[string]nodeprobe.Observation) (titles, activity map[string]string) {
	view := s.reconcile(panes, observations)
	titles = view.paneTitles(panes)
	if view == nil || s.activity.read == nil {
		return titles, nil
	}
	ctx, cancel := context.WithTimeout(ctx, activityBudget)
	defer cancel()
	return titles, s.projectActivity(ctx, view, panes, observations)
}

func (s *Service) projectActivity(ctx context.Context, view *projection, panes []discovery.Pane, observations map[string]nodeprobe.Observation) map[string]string {
	activity := make(map[string]string)
	roots := make(map[string]*activitySample)
	for _, pane := range panes {
		ref := paneRef(pane)
		if observations[ref].Provider != "antigravity" {
			continue
		}
		activity[ref] = "unknown"
		if b := view.bound[ref]; b.uuid != "" {
			if _, sampled := roots[b.root]; !sampled {
				roots[b.root] = s.sampleActivity(ctx, b.root, view.roots[b.root])
			}
		}
	}
	// One fence for all rows: a concurrent generation change cannot leave
	// half of the same root's rows using the old sample in this publication.
	current := s.view.Load()
	for ref := range activity {
		b, found := view.bound[ref]
		if !found || current.bound[ref] != b {
			continue
		}
		value := "idle"
		if b.uuid != "" {
			sample := roots[b.root]
			if sample == nil || !sample.valid || current.roots[b.root] != sample.root {
				continue
			}
			if observed := sample.values[b.uuid]; observed != "" {
				value = observed
			}
		}
		activity[ref] = value
	}
	return activity
}

func (s *Service) sampleActivity(ctx context.Context, root string, target *activityRoot) *activitySample {
	if target == nil {
		return nil
	}
	c := &s.activity
	for ctx.Err() == nil {
		c.mu.Lock()
		view := s.view.Load()
		if view.roots[root] != target {
			c.mu.Unlock()
			return nil
		}
		if c.samples == nil {
			c.samples = make(map[string]*activitySample)
		}
		for path, sample := range c.samples {
			if view.roots[path] == nil && sample.done == nil {
				delete(c.samples, path)
			}
		}
		if old := c.samples[root]; old != nil {
			if done := old.done; done != nil {
				c.mu.Unlock()
				select {
				case <-done:
					continue
				case <-ctx.Done():
					return nil
				}
			}
			if old.root == target && time.Since(old.started) < activityShareWindow {
				c.mu.Unlock()
				return old
			}
		}
		sample := &activitySample{root: target, started: time.Now(), done: make(chan struct{})}
		c.samples[root] = sample
		c.mu.Unlock()

		ids := make([]string, 0, len(target.bound))
		for _, id := range target.bound {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		values, err := c.read(ctx, root, slices.Compact(ids))

		c.mu.Lock()
		sample.values = values
		if ctx.Err() != nil {
			// Waiters may still have time; don't turn the producer's own
			// deadline into a cached 500 ms fault for those workspaces.
			delete(c.samples, root)
		} else {
			sample.valid = err == nil && s.view.Load().roots[root] == target
		}
		close(sample.done)
		sample.done = nil
		c.mu.Unlock()
		return sample
	}
	return nil
}
