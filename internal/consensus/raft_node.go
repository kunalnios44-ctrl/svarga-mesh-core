package consensus

import (
	"errors"
	"os"
	"sync"
)

var ErrInvalidRaftState = errors.New("consensus: invalid raft state")

type Role uint8

const (
	Follower Role = iota
	Candidate
	Leader
)

type RaftNode struct {
	mu          sync.RWMutex
	id          string
	role        Role
	term        uint64
	votedFor    string
	meta        *MetaStore
	log         []LogEntry
	commitIndex uint64
}

func NewRaftNode(id string) *RaftNode {
	return &RaftNode{id: id, role: Follower}
}

// NewRaftNodeWithMetaStore restores the durable term and vote before serving RPCs.
// The replicated log remains in-memory until a durable log store is integrated.
func NewRaftNodeWithMetaStore(id string, store *MetaStore) (*RaftNode, error) {
	if id == "" || store == nil {
		return nil, ErrInvalidRaftState
	}
	n := &RaftNode{id: id, role: Follower, meta: store}
	meta, err := store.Load()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		return n, nil
	}
	n.term = meta.CurrentTerm
	n.votedFor = meta.VotedFor
	return n, nil
}

func (n *RaftNode) persistLocked(term uint64, vote string) error {
	if n.meta == nil {
		return nil
	}
	return n.meta.Save(Metadata{CurrentTerm: term, VotedFor: vote})
}

func (n *RaftNode) ID() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.id
}

func (n *RaftNode) Role() Role {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.role
}

func (n *RaftNode) Term() uint64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.term
}

func (n *RaftNode) VotedFor() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.votedFor
}

func (n *RaftNode) BecomeCandidate() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	nextTerm := n.term + 1
	if err := n.persistLocked(nextTerm, n.id); err != nil {
		return err
	}

	n.term = nextTerm
	n.role = Candidate
	n.votedFor = n.id
	return nil
}

func (n *RaftNode) BecomeLeader() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.role != Candidate {
		return ErrInvalidRaftState
	}

	n.role = Leader
	return nil
}

func (n *RaftNode) BecomeFollower(term uint64) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if term < n.term {
		return ErrInvalidRaftState
	}

	vote := n.votedFor
	if term > n.term {
		vote = ""
	}
	if err := n.persistLocked(term, vote); err != nil {
		return err
	}
	n.term = term
	n.votedFor = vote
	n.role = Follower
	return nil
}
