package consensus

import (
	"path/filepath"
	"testing"
)

func TestNewRaftNode(t *testing.T) {
	n := NewRaftNode("node-1")
	if n.ID() != "node-1" {
		t.Fatalf("expected ID node-1, got %q", n.ID())
	}
	if n.Role() != Follower {
		t.Fatalf("expected Follower, got %v", n.Role())
	}
	if n.Term() != 0 {
		t.Fatalf("expected term 0, got %d", n.Term())
	}
	if n.VotedFor() != "" {
		t.Fatalf("expected empty votedFor, got %q", n.VotedFor())
	}
}

func TestBecomeCandidate(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeCandidate(); err != nil {
		t.Fatalf("expected candidate transition, got %v", err)
	}
	if n.Role() != Candidate {
		t.Fatalf("expected Candidate, got %v", n.Role())
	}
	if n.Term() != 1 {
		t.Fatalf("expected term 1, got %d", n.Term())
	}
	if n.VotedFor() != "node-1" {
		t.Fatalf("expected self-vote, got %q", n.VotedFor())
	}
}

func TestBecomeCandidatePersistsTermAndSelfVote(t *testing.T) {
	store := NewMetaStore(filepath.Join(t.TempDir(), "meta.json"))
	n, err := NewRaftNodeWithMetaStore("node-1", store)
	if err != nil {
		t.Fatal(err)
	}
	if err := n.BecomeCandidate(); err != nil {
		t.Fatalf("candidate transition failed: %v", err)
	}

	restarted, err := NewRaftNodeWithMetaStore("node-1", store)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Term() != 1 || restarted.VotedFor() != "node-1" {
		t.Fatalf("restored term/vote = %d/%q, want 1/%q", restarted.Term(), restarted.VotedFor(), "node-1")
	}
}

func TestBecomeCandidateLeavesStateUnchangedWhenPersistenceFails(t *testing.T) {
	store := NewMetaStore(filepath.Join(t.TempDir(), "missing", "meta.json"))
	n, err := NewRaftNodeWithMetaStore("node-1", store)
	if err != nil {
		t.Fatal(err)
	}

	err = n.BecomeCandidate()
	if err == nil {
		t.Fatal("expected persistence error")
	}
	if n.Role() != Follower || n.Term() != 0 || n.VotedFor() != "" {
		t.Fatalf("state changed after failed persistence: role=%v term=%d vote=%q", n.Role(), n.Term(), n.VotedFor())
	}
}

func TestBecomeLeader(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeLeader(); err != ErrInvalidRaftState {
		t.Fatalf("expected ErrInvalidRaftState, got %v", err)
	}
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if err := n.BecomeLeader(); err != nil {
		t.Fatalf("expected candidate to become leader, got %v", err)
	}
	if n.Role() != Leader {
		t.Fatalf("expected Leader, got %v", n.Role())
	}
}

func TestBecomeFollowerRejectsStaleTerm(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if err := n.BecomeFollower(0); err != ErrInvalidRaftState {
		t.Fatalf("expected ErrInvalidRaftState, got %v", err)
	}
	if n.Term() != 1 {
		t.Fatalf("expected term to remain 1, got %d", n.Term())
	}
}

func TestBecomeFollowerPreservesVoteInSameTerm(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if err := n.BecomeFollower(1); err != nil {
		t.Fatalf("same-term follower transition failed: %v", err)
	}
	if n.Role() != Follower {
		t.Fatalf("expected Follower, got %v", n.Role())
	}
	if n.VotedFor() != "node-1" {
		t.Fatalf("same-term transition cleared vote: got %q", n.VotedFor())
	}
}

func TestBecomeFollowerClearsVoteInHigherTerm(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if err := n.BecomeFollower(2); err != nil {
		t.Fatalf("higher-term follower transition failed: %v", err)
	}
	if n.Role() != Follower || n.Term() != 2 || n.VotedFor() != "" {
		t.Fatalf("unexpected higher-term state: role=%v term=%d vote=%q", n.Role(), n.Term(), n.VotedFor())
	}
}

func TestRepeatedElectionIncrementsTerm(t *testing.T) {
	n := NewRaftNode("node-1")
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if n.Term() != 1 {
		t.Fatalf("expected term 1, got %d", n.Term())
	}
	if err := n.BecomeCandidate(); err != nil {
		t.Fatal(err)
	}
	if n.Term() != 2 {
		t.Fatalf("expected term 2 after new election, got %d", n.Term())
	}
	if n.VotedFor() != "node-1" {
		t.Fatalf("expected self-vote, got %q", n.VotedFor())
	}
}
