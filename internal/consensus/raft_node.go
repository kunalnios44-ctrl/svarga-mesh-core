package consensus

import (
	"errors"
	"os"
	"sync"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/wal"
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
	logWAL      *wal.DiskWAL
	log         []LogEntry
	commitIndex uint64
}

func NewRaftNode(id string) *RaftNode {
	return &RaftNode{id: id, role: Follower}
}

// NewRaftNodeWithMetaStore restores the durable term and vote before serving RPCs.
// The replicated log remains in-memory unless a WAL is supplied with
// NewRaftNodeWithStorage.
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

// NewRaftNodeWithStorage restores durable term/vote metadata and the latest
// complete log snapshot before the node can participate in consensus.
func NewRaftNodeWithStorage(id string, meta *MetaStore, logWAL *wal.DiskWAL) (*RaftNode, error) {
	if logWAL == nil {
		return nil, ErrInvalidRaftState
	}
	n, err := NewRaftNodeWithMetaStore(id, meta)
	if err != nil {
		return nil, err
	}
	n.logWAL = logWAL

	records, err := logWAL.ReadAll()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		var snapshot raftLogSnapshot
		if err := jsonUnmarshalLogSnapshot(record, &snapshot); err != nil {
			return nil, err
		}
		if snapshot.CommitIndex > uint64(len(snapshot.Entries)) {
			return nil, ErrInvalidRaftState
		}
		for _, entry := range snapshot.Entries {
			if entry.Term == 0 || entry.Term > n.term {
				return nil, ErrInvalidRaftState
			}
		}
		n.log = cloneEntries(snapshot.Entries)
		n.commitIndex = snapshot.CommitIndex
	}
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
