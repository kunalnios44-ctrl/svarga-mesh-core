package faultsim

import "testing"

func TestDeterministicFaultReplayAndRecovery(t *testing.T) {
	steps := []Step{
		{Seq: 1, Epoch: 1, Holder: "node-a", Payload: "init-state"},
		{Seq: 2, Epoch: 1, Holder: "node-a", Payload: "partial-write", Fault: FaultTruncateWAL},
		{Seq: 3, Epoch: 2, Holder: "node-b", Payload: "new-leader-takeover"},
		{Seq: 4, Epoch: 1, Holder: "node-a", Payload: "stale-writer-attempt", Fault: FaultStaleEpoch},
		{Seq: 5, Epoch: 2, Holder: "node-b", Payload: "lease-drop", Fault: FaultLeaseExpire},
		{Seq: 6, Epoch: 2, Holder: "node-b", Payload: "lease-reacquired"},
	}

	h1 := NewHarness(1, "node-a")
	r1 := h1.Run(42, steps)

	h2 := NewHarness(1, "node-a")
	r2 := h2.Run(42, steps)

	if len(r1.InvariantErrors) != 0 {
		t.Fatalf("unexpected invariant errors: %v", r1.InvariantErrors)
	}
	if !r1.RecoveredTail {
		t.Fatalf("expected RecoveredTail=true after torn WAL tail")
	}
	if r1.RejectedCount < 1 {
		t.Fatalf("expected stale epoch write to be rejected after epoch 2 takeover, got %d", r1.RejectedCount)
	}
	if r1.FinalEpoch != 2 || r1.CurrentHolder != "node-b" {
		t.Fatalf("unexpected final state: epoch=%d holder=%s", r1.FinalEpoch, r1.CurrentHolder)
	}
	if r1.AppliedCount != r2.AppliedCount || r1.RejectedCount != r2.RejectedCount {
		t.Fatalf("non-deterministic replay detected: r1=%+v r2=%+v", r1, r2)
	}
}
