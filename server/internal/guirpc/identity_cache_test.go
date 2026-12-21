package guirpc

import (
	"context"
	"testing"
	"time"
)

func TestDetectionGenerationAcceptAfterNormalContextCleanup(t *testing.T) {
	m := NewManager()
	defer m.Close()
	parent, cancel := context.WithCancel(context.Background())
	ctx, finish := m.BeginDetection(parent)
	entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now()}
	m.mu.Lock()
	m.consumeIdentityLocked(ctx, entry)
	m.identities["owned"] = entry
	m.mu.Unlock()
	cancel() // worker ctx resource cleanup precedes final inventory publication
	finish(true)
	finish(false) // settlement is one-shot
	if m.identities["owned"] != entry || !entry.committed || len(entry.owners) != 0 {
		t.Fatal("normal ctx cleanup or repeated settlement discarded accepted evidence")
	}
}

func TestDetectionGenerationJoinedOwnerSurvivesProducerRejection(t *testing.T) {
	m := NewManager()
	defer m.Close()
	producer, reject := m.BeginDetection(context.Background())
	waiter, accept := m.BeginDetection(context.Background())
	entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now()}
	flight := &identityFlight{key: entry.key, owners: make(map[*detectionGeneration]struct{})}
	m.mu.Lock()
	m.ownIdentityLocked(producer, entry)
	m.identities["owned"] = entry
	m.identityFlights["owned"] = flight
	m.joinIdentityLocked(producer, flight)
	m.joinIdentityLocked(waiter, flight) // claim BEFORE waiting/unlocking
	m.mu.Unlock()
	reject(false)
	if m.identities["owned"] != entry || len(entry.owners) != 1 || len(flight.owners) != 1 {
		t.Fatal("producer failure erased a live consumer's provisional proof")
	}
	m.mu.Lock()
	m.consumeIdentityLocked(waiter, entry)
	m.mu.Unlock()
	accept(true)
	if m.identities["owned"] != entry || !entry.committed || len(entry.owners) != 0 {
		t.Fatal("accepted waiter did not commit shared proof")
	}
	delete(m.identityFlights, "owned")
}

func TestDetectionGenerationFailureCannotEraseCommittedProof(t *testing.T) {
	m := NewManager()
	defer m.Close()
	ctx, reject := m.BeginDetection(context.Background())
	entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now(), committed: true}
	m.mu.Lock()
	m.ownIdentityLocked(ctx, entry)
	m.identities["owned"] = entry
	m.mu.Unlock()
	reject(false)
	if m.identities["owned"] != entry || !entry.committed {
		t.Fatal("unrelated failed generation discarded an already accepted proof")
	}
}

func TestDetectionGenerationRejectedOrExpiredProofIsNotRetained(t *testing.T) {
	for _, expired := range []bool{false, true} {
		m := NewManager()
		ctx, finish := m.BeginDetection(context.Background())
		entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now()}
		if expired {
			entry.born = entry.born.Add(-identityTTL)
		}
		m.mu.Lock()
		m.ownIdentityLocked(ctx, entry)
		m.identities["owned"] = entry
		m.mu.Unlock()
		finish(expired)
		if len(m.identities) != 0 {
			t.Fatalf("retained rejected/expired evidence: expired=%v", expired)
		}
		m.Close()
	}
}

func TestDetectionFailedBorrowCannotCommitWhenOtherCatalogWorkSucceeds(t *testing.T) {
	m := NewManager()
	defer m.Close()
	original, reject := m.BeginDetection(context.Background())
	borrower, acceptRest := m.BeginDetection(context.Background())
	entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now()}
	m.mu.Lock()
	m.consumeIdentityLocked(original, entry)
	m.ownIdentityLocked(borrower, entry) // JOIN protects lifetime, not consumption
	m.identities["owned"] = entry
	m.mu.Unlock()
	m.releaseUnconsumedIdentity(borrower, entry.key)
	if borrower.Err() != nil {
		t.Fatal("per-pane lookup failure canceled unrelated scan work")
	}
	if len(entry.owners) != 1 {
		t.Fatal("failed borrower retained its provisional protection")
	}
	reject(false)
	acceptRest(true)
	if len(m.identities) != 0 || entry.committed {
		t.Fatal("unconsumed proof committed through other successful catalog work")
	}
}

func TestDetectionJoinedButUnconsumedOwnerCannotCommit(t *testing.T) {
	m := NewManager()
	defer m.Close()
	ctx, finish := m.BeginDetection(context.Background())
	entry := &identityEntry{key: identityKey{ref: "owned"}, born: time.Now()}
	m.mu.Lock()
	m.ownIdentityLocked(ctx, entry)
	m.identities["owned"] = entry
	m.mu.Unlock()
	finish(true)
	if len(m.identities) != 0 || entry.committed {
		t.Fatal("JOIN alone became successful proof consumption")
	}
}

func TestDetectionUnscopedCallerDoesNotCommitGenerationProof(t *testing.T) {
	m := NewManager()
	defer m.Close()
	entry := &identityEntry{born: time.Now()}
	m.mu.Lock()
	m.ownIdentityLocked(context.Background(), entry)
	m.mu.Unlock()
	if entry.committed || len(entry.owners) != 0 {
		t.Fatal("direct Detect caller acquired cross-generation cache ownership")
	}
}
