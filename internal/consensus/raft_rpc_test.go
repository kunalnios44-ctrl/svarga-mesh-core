package consensus

import (
	"path/filepath"
	"testing"
)

func TestRequestVoteGrantsOnlyOneVotePerTerm(t *testing.T) {
	n := NewRaftNode("follower")
	first, err := n.RequestVote(RequestVoteArgs{Term: 1, CandidateID: "candidate-a"})
	if err != nil || !first.VoteGranted {
		t.Fatalf("first vote: %+v %v", first, err)
	}
	second, err := n.RequestVote(RequestVoteArgs{Term: 1, CandidateID: "candidate-b"})
	if err != nil || second.VoteGranted {
		t.Fatalf("second vote granted: %+v %v", second, err)
	}
}

func TestRequestVoteRejectsOutdatedLog(t *testing.T) {
	n := NewRaftNode("follower")
	_, err := n.AppendEntries(AppendEntriesArgs{Term: 1, LeaderID: "leader", Entries: []LogEntry{{Term: 1, Data: []byte("x")}}})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := n.RequestVote(RequestVoteArgs{Term: 2, CandidateID: "stale"})
	if err != nil || reply.VoteGranted {
		t.Fatalf("stale candidate got vote: %+v %v", reply, err)
	}
}

func TestRequestVotePersistsTermAndVote(t *testing.T) {
	store := NewMetaStore(filepath.Join(t.TempDir(), "meta.json"))
	n, err := NewRaftNodeWithMetaStore("follower", store)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := n.RequestVote(RequestVoteArgs{Term: 7, CandidateID: "candidate"})
	if err != nil || !reply.VoteGranted {
		t.Fatalf("vote failed: %+v %v", reply, err)
	}
	restarted, err := NewRaftNodeWithMetaStore("follower", store)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Term() != 7 || restarted.VotedFor() != "candidate" {
		t.Fatalf("restored term/vote = %d/%q", restarted.Term(), restarted.VotedFor())
	}
}

func TestAppendEntriesStaleTermAndConflict(t *testing.T) {
	n := NewRaftNode("follower")
	_, err := n.AppendEntries(AppendEntriesArgs{Term: 2, LeaderID: "leader", Entries: []LogEntry{{Term: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	stale, err := n.AppendEntries(AppendEntriesArgs{Term: 1, LeaderID: "old"})
	if err != nil || stale.Success || stale.Term != 2 {
		t.Fatalf("stale append accepted: %+v %v", stale, err)
	}
	conflict, err := n.AppendEntries(AppendEntriesArgs{Term: 2, LeaderID: "leader", PrevLogIndex: 1, PrevLogTerm: 1})
	if err != nil || conflict.Success || conflict.ConflictIndex != 1 {
		t.Fatalf("expected conflict: %+v %v", conflict, err)
	}
}

func TestAppendEntriesReplicatesAndCommits(t *testing.T) {
	n := NewRaftNode("follower")
	reply, err := n.AppendEntries(AppendEntriesArgs{Term: 3, LeaderID: "leader", Entries: []LogEntry{{Term: 3, Data: []byte("one")}, {Term: 3, Data: []byte("two")}}, LeaderCommit: 9})
	if err != nil || !reply.Success {
		t.Fatalf("append failed: %+v %v", reply, err)
	}
	if n.LastLogIndex() != 2 || n.CommitIndex() != 2 {
		t.Fatalf("last/commit = %d/%d", n.LastLogIndex(), n.CommitIndex())
	}
}

func TestAppendEntriesReplacesConflictingSuffix(t *testing.T) {
	n := NewRaftNode("follower")
	_, err := n.AppendEntries(AppendEntriesArgs{Term: 1, LeaderID: "leader", Entries: []LogEntry{{Term: 1}, {Term: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := n.AppendEntries(AppendEntriesArgs{Term: 2, LeaderID: "new-leader", PrevLogIndex: 1, PrevLogTerm: 1, Entries: []LogEntry{{Term: 2}}})
	if err != nil || !reply.Success || n.LastLogIndex() != 2 {
		t.Fatalf("replacement failed: %+v last=%d err=%v", reply, n.LastLogIndex(), err)
	}
}

func TestRaftRPCRejectsMissingPeerIdentity(t *testing.T) {
	n := NewRaftNode("node")
	if _, err := n.RequestVote(RequestVoteArgs{Term: 1}); err != ErrInvalidRPC {
		t.Fatalf("expected ErrInvalidRPC, got %v", err)
	}
	if _, err := n.AppendEntries(AppendEntriesArgs{Term: 1}); err != ErrInvalidRPC {
		t.Fatalf("expected ErrInvalidRPC, got %v", err)
	}
}
