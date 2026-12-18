package controlplane

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/lease"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
)

func TestCoordinatorLifecycleAndAuditChain(t *testing.T) {
	now := time.Date(2026, 12, 2, 16, 40, 0, 0, time.UTC)
	validDigest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	pol := &policy.Engine{
		MaxTTL:          10 * time.Minute,
		AllowedWorkload: map[string]bool{"platform-worker-eu": true},
		AllowedEgress:   map[string]bool{"artifacts.eu.internal:443": true},
	}
	aud := &audit.Log{}
	coord := NewCoordinator(pol, aud)

	_, deniedEval, err := coord.Admit(policy.Request{
		LeaseID: "lease-denied-1", WorkloadID: "untrusted-agent",
		ArtifactDigest: validDigest, TTL: 2 * time.Minute,
	}, now)
	if err == nil || deniedEval.Decision != policy.DecisionDeny {
		t.Fatalf("expected DENY for untrusted workload, got eval=%+v err=%v", deniedEval, err)
	}

	l, eval, err := coord.Admit(policy.Request{
		LeaseID: "lease-ok-1", WorkloadID: "platform-worker-eu",
		ArtifactDigest: validDigest, TTL: 5 * time.Minute,
		EgressTargets: []string{"artifacts.eu.internal:443"},
	}, now.Add(5*time.Second))
	if err != nil || eval.Decision != policy.DecisionAllow {
		t.Fatalf("expected ALLOW for valid request, got eval=%+v err=%v", eval, err)
	}
	if l.State != lease.StateAdmitted {
		t.Fatalf("expected ADMITTED state, got %s", l.State)
	}
	if err := coord.Activate("lease-ok-1", now.Add(10*time.Second)); err != nil {
		t.Fatalf("expected Activate to succeed, got %v", err)
	}
	if l.State != lease.StateActive {
		t.Fatalf("expected ACTIVE state, got %s", l.State)
	}
	if err := coord.Revoke("lease-ok-1", now.Add(20*time.Second)); err != nil {
		t.Fatalf("expected Revoke to succeed, got %v", err)
	}
	if l.State != lease.StateRevoked {
		t.Fatalf("expected REVOKED state, got %s", l.State)
	}
	if err := coord.VerifyAudit(); err != nil {
		t.Fatalf("expected audit chain to be valid, got %v", err)
	}
}

func TestCoordinatorRejectsDuplicateLeaseIDs(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	digest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	coord := NewCoordinator(&policy.Engine{
		MaxTTL: time.Minute, AllowedWorkload: map[string]bool{"worker": true},
		AllowedEgress: map[string]bool{},
	}, &audit.Log{})
	req := policy.Request{LeaseID: "duplicate-1", WorkloadID: "worker", ArtifactDigest: digest, TTL: 30 * time.Second}
	if _, _, err := coord.Admit(req, now); err != nil {
		t.Fatalf("first admission failed: %v", err)
	}
	_, evaluation, err := coord.Admit(req, now)
	if !errors.Is(err, ErrDuplicateLease) {
		t.Fatalf("duplicate error = %v, want %v", err, ErrDuplicateLease)
	}
	if evaluation.Reason != "DUPLICATE_LEASE_ID" {
		t.Fatalf("duplicate reason = %q", evaluation.Reason)
	}
}

func TestCoordinatorConcurrentAdmissionsAndTransitions(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	validDigest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	pol := &policy.Engine{
		MaxTTL: time.Hour, AllowedWorkload: map[string]bool{"worker": true},
		AllowedEgress: map[string]bool{"artifacts.internal:443": true},
	}
	coord := NewCoordinator(pol, &audit.Log{})

	const count = 32
	var wg sync.WaitGroup
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("lease-%d", i)
			_, _, err := coord.Admit(policy.Request{
				LeaseID: id, WorkloadID: "worker", ArtifactDigest: validDigest,
				TTL: 30 * time.Minute, EgressTargets: []string{"artifacts.internal:443"},
			}, now)
			if err != nil {
				errs <- err
				return
			}
			if err := coord.Activate(id, now.Add(time.Second)); err != nil {
				errs <- err
				return
			}
			if err := coord.Revoke(id, now.Add(2*time.Second)); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent coordinator operation failed: %v", err)
	}
	if got := coord.Audit.Len(); got != count*3 {
		t.Fatalf("audit record count = %d, want %d", got, count*3)
	}
	if err := coord.VerifyAudit(); err != nil {
		t.Fatalf("audit chain invalid after concurrent operations: %v", err)
	}
}
