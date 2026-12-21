package guirpc

import (
	"context"
	"errors"
	"time"

	"github.com/agentmirror/agentmirror/internal/bridge"
	"github.com/agentmirror/agentmirror/internal/discovery"
)

const identityTTL = 5 * time.Second
const identityCapacity = 128

var errIdentityEpochChanged = errors.New("native detection epoch changed")

type identityEpoch struct {
	session               *session
	pid                   int
	birth, provider, mode string
	stream, nativeSession string
	switching, ended      bool
}

type identityKey struct {
	ref, command, cwd, tmuxSession string
	root                           int
	epoch                          identityEpoch
}

type identityEntry struct {
	key       identityKey
	proof     *bridge.NativeIdentity
	born      time.Time
	committed bool
	owners    map[*detectionGeneration]bool // false=joined borrow, true=actually consumed
}

type identityFlight struct {
	key    identityKey
	done   chan struct{}
	entry  *identityEntry
	err    error
	owners map[*detectionGeneration]struct{}
}

type detectionGeneration struct{ finished bool }
type detectionGenerationKey struct{}

// BeginDetection gives each global/workspace execution a distinct token. The
// caller finishes BEFORE normal ctx cleanup; successful cleanup is not failure.
// @inv Failed generations discard only their uncommitted proof references.
func (m *Manager) BeginDetection(ctx context.Context) (context.Context, func(bool)) {
	generation := &detectionGeneration{}
	return context.WithValue(ctx, detectionGenerationKey{}, generation), func(success bool) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if generation.finished {
			return
		}
		generation.finished = true
		success = success && m.ctx.Err() == nil
		for _, flight := range m.identityFlights {
			delete(flight.owners, generation)
		}
		for ref, entry := range m.identities {
			consumed, owns := entry.owners[generation]
			if !owns {
				continue
			}
			delete(entry.owners, generation)
			entry.committed = entry.committed || (success && consumed && time.Since(entry.born) < identityTTL && m.detectionEpochLocked(ref) == entry.key.epoch)
			if !entry.committed && len(entry.owners) == 0 {
				delete(m.identities, ref)
			}
		}
	}
}

// detectionEpochLocked reads only bounded in-memory state, in m -> s -> w order.
func (m *Manager) detectionEpochLocked(ref string) identityEpoch {
	s := m.sessions[ref]
	if s == nil {
		return identityEpoch{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.mu.Lock()
	defer s.w.mu.Unlock()
	return identityEpochWithSessionLocks(s)
}

// Caller holds both s.mu and s.w.mu; also used at atomic bridge retirement.
func identityEpochWithSessionLocks(s *session) identityEpoch {
	return identityEpoch{session: s, pid: s.process.PID, birth: s.process.Started,
		provider: s.process.Provider, mode: s.process.Mode, stream: s.w.stream,
		nativeSession: s.w.sessionID, switching: s.switching, ended: s.ctx.Err() != nil}
}

func identityKeyFor(p discovery.Pane, epoch identityEpoch) identityKey {
	return identityKey{ref: refOf(p), command: p.Command, cwd: p.CWD,
		tmuxSession: p.Session, root: p.PanePID, epoch: epoch}
}

// ownIdentityLocked does not renew born. A concurrent successful generation can
// commit shared evidence without being erased by a failed producer generation.
func (m *Manager) ownIdentityLocked(ctx context.Context, entry *identityEntry) {
	generation, _ := ctx.Value(detectionGenerationKey{}).(*detectionGeneration)
	if generation != nil && !generation.finished {
		if entry.owners == nil {
			entry.owners = make(map[*detectionGeneration]bool)
		}
		if _, exists := entry.owners[generation]; !exists && len(entry.owners) < 3 {
			entry.owners[generation] = false
		}
	}
}

// consumeIdentityLocked is called only at Detect's successful final validation,
// not at JOIN/store. An abandoned borrower cannot commit someone else's proof.
func (m *Manager) consumeIdentityLocked(ctx context.Context, entry *identityEntry) {
	m.ownIdentityLocked(ctx, entry)
	owner, _ := ctx.Value(detectionGenerationKey{}).(*detectionGeneration)
	if owner != nil && !owner.finished && ctx.Err() == nil {
		if _, joined := entry.owners[owner]; joined {
			entry.owners[owner] = true
		}
	}
}

// releaseUnconsumedIdentity ends a failed per-pane borrow without canceling the
// scan: other panes may still publish successfully. Earlier consumed evidence is
// not a failed borrow, and an already committed proof is never discarded here.
func (m *Manager) releaseUnconsumedIdentity(ctx context.Context, key identityKey) {
	owner, _ := ctx.Value(detectionGenerationKey{}).(*detectionGeneration)
	if owner == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	entry := m.identities[key.ref]
	if entry != nil && entry.key == key {
		if consumed := entry.owners[owner]; consumed {
			return
		}
		delete(entry.owners, owner)
		if !entry.committed && len(entry.owners) == 0 {
			delete(m.identities, key.ref)
		}
	}
	if flight := m.identityFlights[key.ref]; flight != nil && flight.key == key {
		delete(flight.owners, owner)
	}
}

// joinIdentityLocked records a waiter before releasing the mutex. Otherwise a
// failed producer could remove provisional evidence before a live waiter claims it.
func (m *Manager) joinIdentityLocked(ctx context.Context, flight *identityFlight) {
	owner, _ := ctx.Value(detectionGenerationKey{}).(*detectionGeneration)
	if owner != nil && !owner.finished && len(flight.owners) < 3 {
		flight.owners[owner] = struct{}{}
		if entry := m.identities[flight.key.ref]; entry != nil && entry.key == flight.key {
			m.ownIdentityLocked(ctx, entry)
		}
	}
}

// detectIdentity single-flights the ENTIRE lookup, including the hit guard.
// Same-ref changed keys wait too, so an older probe cannot overwrite a newer
// identity. At most four producers exist; slot waiters register no work item.
// @inv No mutex spans syscalls, slot waits, or cancellation; no background retry.
func (m *Manager) detectIdentity(ctx context.Context, p discovery.Pane, epoch identityEpoch) (*identityEntry, error) {
	key := identityKeyFor(p, epoch)
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		m.mu.Lock()
		if m.ctx.Err() != nil || m.detectionEpochLocked(key.ref) != epoch {
			m.mu.Unlock()
			return nil, errIdentityEpochChanged
		}
		flight := m.identityFlights[key.ref]
		if flight != nil && flight.key == key {
			m.joinIdentityLocked(ctx, flight)
		}
		m.mu.Unlock()
		if flight != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-m.ctx.Done():
				return nil, m.ctx.Err()
			case <-flight.done:
			}
			if flight.key != key || errors.Is(flight.err, context.Canceled) || errors.Is(flight.err, context.DeadlineExceeded) {
				continue
			}
			m.mu.Lock()
			valid := ctx.Err() == nil && m.ctx.Err() == nil && m.detectionEpochLocked(key.ref) == epoch
			entry := flight.entry
			if valid && entry != nil && time.Since(entry.born) < identityTTL && (m.identities[key.ref] == nil || m.identities[key.ref] == entry) {
				m.ownIdentityLocked(ctx, entry)
			} else if entry != nil {
				valid = false
			}
			m.mu.Unlock()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !valid {
				continue
			}
			return entry, flight.err
		}
		select {
		case m.identitySlots <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-m.ctx.Done():
			return nil, m.ctx.Err()
		}
		m.mu.Lock()
		if m.identityFlights[key.ref] != nil {
			m.mu.Unlock()
			<-m.identitySlots
			continue
		}
		if ctx.Err() != nil || m.ctx.Err() != nil || m.detectionEpochLocked(key.ref) != epoch {
			m.mu.Unlock()
			<-m.identitySlots
			return nil, errIdentityEpochChanged
		}
		previous := m.identities[key.ref]
		if previous != nil && (previous.key != key || time.Since(previous.born) >= identityTTL) {
			delete(m.identities, key.ref)
			previous = nil
		}
		flight = &identityFlight{key: key, done: make(chan struct{}), owners: make(map[*detectionGeneration]struct{})}
		m.joinIdentityLocked(ctx, flight)
		m.identityFlights[key.ref] = flight
		m.mu.Unlock()

		probeCtx, cancel := context.WithCancel(ctx)
		stop := context.AfterFunc(m.ctx, cancel)
		var old *bridge.NativeIdentity
		if previous != nil {
			old = previous.proof
		}
		proof, hit, err := bridge.NewPane(p.Socket, p.PaneID).NativeIdentityHint(probeCtx, old)
		if probeCtx.Err() != nil {
			err = probeCtx.Err()
		}
		stop()
		cancel()
		born := time.Now()
		m.mu.Lock()
		if ctx.Err() != nil {
			err = ctx.Err()
		} else if m.ctx.Err() != nil || m.detectionEpochLocked(key.ref) != epoch {
			err = errIdentityEpochChanged
		}
		if err == nil {
			entry := &identityEntry{key: key, proof: proof, born: born}
			if hit && previous != nil {
				entry = previous
			}
			if time.Since(entry.born) >= identityTTL {
				err = context.DeadlineExceeded // stale shared evidence is never published
			} else {
				flight.entry = entry
				if entry.owners == nil {
					entry.owners = make(map[*detectionGeneration]bool)
				}
				for owner := range flight.owners {
					if _, joined := entry.owners[owner]; !joined && !owner.finished && len(entry.owners) < 3 {
						entry.owners[owner] = false
					}
				}
				if proof.Cacheable() && (entry.committed || len(entry.owners) > 0) {
					if len(m.identities) >= identityCapacity && m.identities[key.ref] == nil {
						var oldest string
						var earliest time.Time
						for ref, candidate := range m.identities {
							if earliest.IsZero() || candidate.born.Before(earliest) {
								oldest, earliest = ref, candidate.born
							}
						}
						delete(m.identities, oldest)
					}
					m.ownIdentityLocked(ctx, entry)
					m.identities[key.ref] = entry
				} else {
					delete(m.identities, key.ref)
				}
			}
		} else if err != context.Canceled && err != context.DeadlineExceeded && err != errIdentityEpochChanged && !errors.Is(err, bridge.ErrTmuxTimeout) {
			delete(m.identities, key.ref)
		}
		flight.err = err
		delete(m.identityFlights, key.ref)
		close(flight.done)
		m.mu.Unlock()
		<-m.identitySlots
		return flight.entry, err
	}
}
