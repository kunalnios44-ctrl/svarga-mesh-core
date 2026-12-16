package consensus

import (
	"path/filepath"
	"testing"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/wal"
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
	_, err := n.AppendEntries(AppendEntriesArgs{Term: 2, LeaderID: "leader", Entries: []LogEntry{{Term: 2, Data: []byte("x")}}})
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

func TestRaftLogRecoversFromWALAfterRestart(t *testing.T) {
	dir := t.TempDir()
	meta := NewMetaStore(filepath.Join(dir, "meta.json"))
	walPath := filepath.Join(dir, "raft-log.wal")

	logWAL, err := wal.Open(walPath)
	if err != nil {
		t.Fatal(err)
	}
	node, err := NewRaftNodeWithStorage("follower", meta, logWAL)
	if err != nil {
		_ = logWAL.Close()
		t.Fatal(err)
	}
	reply, err := node.AppendEntries(AppendEntriesArgs{
		Term: 4, LeaderID: "leader",
		Entries: []LogEntry{
			{Term: 4, Data: []byte("command-1")},
			{Term: 4, Data: []byte("command-2")},
		},
		LeaderCommit: 1,
	})
	if err != nil || !reply.Success {
		_ = logWAL.Close()
		t.Fatalf("AppendEntries failed: %+v %v", reply, err)
	}
	if err := logWAL.Close(); err != nil {
		t.Fatal(err)
	}

	reopenedWAL, err := wal.Open(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopenedWAL.Close()

	restarted, err := NewRaftNodeWithStorage("follower", meta, reopenedWAL)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Term() != 4 || restarted.LastLogIndex() != 2 || restarted.CommitIndex() != 1 {
		t.Fatalf("recovered state term=%d last=%d commit=%d, want 4/2/1",
			restarted.Term(), restarted.LastLogIndex(), restarted.CommitIndex())
	}
	if restarted.log[0].Term != 4 || string(restarted.log[0].Data) != "command-1" ||
		string(restarted.log[1].Data) != "command-2" {
		t.Fatalf("recovered entries do not match original log: %+v", restarted.log)
	}
}

func TestRaftLogWALFailureDoesNotPublishNewLog(t *testing.T) {
	dir := t.TempDir()
	meta := NewMetaStore(filepath.Join(dir, "meta.json"))
	logWAL, err := wal.Open(filepath.Join(dir, "raft-log.wal"))
	if err != nil {
		t.Fatal(err)
	}
	node, err := NewRaftNodeWithStorage("follower", meta, logWAL)
	if err != nil {
		_ = logWAL.Close()
		t.Fatal(err)
	}
	if err := logWAL.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = node.AppendEntries(AppendEntriesArgs{
		Term: 1, LeaderID: "leader",
		Entries: []LogEntry{{Term: 1, Data: []byte("not-persisted")}},
	})
	if err == nil {
		t.Fatal("expected closed WAL append to fail")
	}
	if node.LastLogIndex() != 0 || node.CommitIndex() != 0 {
		t.Fatalf("log state changed after WAL failure: last=%d commit=%d",
			node.LastLogIndex(), node.CommitIndex())
	}
}
