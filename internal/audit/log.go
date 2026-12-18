package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrAuditChainBroken = errors.New("audit hash chain verification failed")

type Record struct {
	Index     int       `json:"index"`
	Timestamp time.Time `json:"timestamp"`
	LeaseID   string    `json:"lease_id"`
	Action    string    `json:"action"`
	Outcome   string    `json:"outcome"`
	PrevHash  string    `json:"prev_hash"`
	EntryHash string    `json:"entry_hash"`
}

type Log struct {
	mu      sync.RWMutex
	records []Record
}

func (l *Log) Append(leaseID, action, outcome string, now time.Time) Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	idx := len(l.records)
	prevHash := "GENESIS"
	if idx > 0 {
		prevHash = l.records[idx-1].EntryHash
	}
	rec := Record{
		Index:     idx,
		Timestamp: now.UTC(),
		LeaseID:   leaseID,
		Action:    action,
		Outcome:   outcome,
		PrevHash:  prevHash,
	}
	rec.EntryHash = computeRecordHash(rec)
	l.records = append(l.records, rec)
	return rec
}

func (l *Log) VerifyChain() error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	expectedPrev := "GENESIS"
	for i, rec := range l.records {
		if rec.Index != i {
			return fmt.Errorf("%w: unexpected index %d at position %d", ErrAuditChainBroken, rec.Index, i)
		}
		if rec.PrevHash != expectedPrev {
			return fmt.Errorf("%w: prev_hash mismatch at index %d", ErrAuditChainBroken, i)
		}
		if computeRecordHash(rec) != rec.EntryHash {
			return fmt.Errorf("%w: entry_hash tampered at index %d", ErrAuditChainBroken, i)
		}
		expectedPrev = rec.EntryHash
	}
	return nil
}

func (l *Log) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.records)
}

func (l *Log) Records() []Record {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Record, len(l.records))
	copy(out, l.records)
	return out
}

func computeRecordHash(r Record) string {
	payload := fmt.Sprintf(
		"%d|%s|%s|%s|%s|%s",
		r.Index,
		r.Timestamp.Format(time.RFC3339Nano),
		r.LeaseID,
		r.Action,
		r.Outcome,
		r.PrevHash,
	)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
