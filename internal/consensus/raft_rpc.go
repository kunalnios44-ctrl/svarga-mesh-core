package consensus

import "errors"

var ErrInvalidRPC = errors.New("consensus: invalid raft rpc")

// LogEntry is one replicated command. The log is currently in-memory only.
type LogEntry struct {
	Term uint64 `json:"term"`
	Data []byte `json:"data"`
}

type RequestVoteArgs struct {
	Term         uint64
	CandidateID  string
	LastLogIndex uint64
	LastLogTerm  uint64
}
type RequestVoteReply struct {
	Term        uint64
	VoteGranted bool
}

type AppendEntriesArgs struct {
	Term         uint64
	LeaderID     string
	PrevLogIndex uint64
	PrevLogTerm  uint64
	Entries      []LogEntry
	LeaderCommit uint64
}
type AppendEntriesReply struct {
	Term          uint64
	Success       bool
	ConflictIndex uint64
}

func (n *RaftNode) lastLogLocked() (uint64, uint64) {
	if len(n.log) == 0 {
		return 0, 0
	}
	return uint64(len(n.log)), n.log[len(n.log)-1].Term
}

// RequestVote follows Raft's one-vote-per-term and up-to-date-log rules.
func (n *RaftNode) RequestVote(args RequestVoteArgs) (RequestVoteReply, error) {
	if args.CandidateID == "" {
		return RequestVoteReply{}, ErrInvalidRPC
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	reply := RequestVoteReply{Term: n.term}
	if args.Term < n.term {
		return reply, nil
	}
	term, vote := n.term, n.votedFor
	if args.Term > term {
		term, vote = args.Term, ""
	}
	if err := n.persistLocked(term, vote); err != nil {
		return RequestVoteReply{}, err
	}
	if args.Term > n.term {
		n.term, n.votedFor, n.role = term, vote, Follower
	}
	reply.Term = n.term
	lastIndex, lastTerm := n.lastLogLocked()
	upToDate := args.LastLogTerm > lastTerm || (args.LastLogTerm == lastTerm && args.LastLogIndex >= lastIndex)
	if upToDate && (n.votedFor == "" || n.votedFor == args.CandidateID) {
		if n.votedFor != args.CandidateID {
			if err := n.persistLocked(n.term, args.CandidateID); err != nil {
				return RequestVoteReply{}, err
			}
			n.votedFor = args.CandidateID
		}
		reply.VoteGranted = true
	}
	return reply, nil
}

// AppendEntries validates the prefix, reconciles uncommitted conflicts and advances commitIndex.
// The log itself is not durable yet; WAL integration remains outstanding.
func (n *RaftNode) AppendEntries(args AppendEntriesArgs) (AppendEntriesReply, error) {
	if args.LeaderID == "" {
		return AppendEntriesReply{}, ErrInvalidRPC
	}
	for _, e := range args.Entries {
		if e.Term == 0 || e.Term > args.Term {
			return AppendEntriesReply{}, ErrInvalidRPC
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	reply := AppendEntriesReply{Term: n.term}
	if args.Term < n.term {
		return reply, nil
	}
	if args.Term > n.term {
		if err := n.persistLocked(args.Term, ""); err != nil {
			return AppendEntriesReply{}, err
		}
		n.term, n.votedFor = args.Term, ""
	}
	n.role = Follower
	reply.Term = n.term
	lastIndex, _ := n.lastLogLocked()
	if args.PrevLogIndex > lastIndex {
		reply.ConflictIndex = lastIndex + 1
		return reply, nil
	}
	if args.PrevLogIndex > 0 && n.log[args.PrevLogIndex-1].Term != args.PrevLogTerm {
		conflictTerm, index := n.log[args.PrevLogIndex-1].Term, args.PrevLogIndex
		for index > 1 && n.log[index-2].Term == conflictTerm {
			index--
		}
		reply.ConflictIndex = index
		return reply, nil
	}
	for i, incoming := range args.Entries {
		index := args.PrevLogIndex + uint64(i) + 1
		if index <= uint64(len(n.log)) {
			if n.log[index-1].Term != incoming.Term {
				if index <= n.commitIndex {
					return AppendEntriesReply{}, ErrInvalidRaftState
				}
				n.log = n.log[:index-1]
				n.log = append(n.log, cloneEntry(incoming))
				for _, rest := range args.Entries[i+1:] {
					n.log = append(n.log, cloneEntry(rest))
				}
				break
			}
			continue
		}
		n.log = append(n.log, cloneEntry(incoming))
	}
	lastIndex, _ = n.lastLogLocked()
	if args.LeaderCommit > n.commitIndex {
		n.commitIndex = args.LeaderCommit
		if n.commitIndex > lastIndex {
			n.commitIndex = lastIndex
		}
	}
	reply.Success = true
	return reply, nil
}

func cloneEntry(e LogEntry) LogEntry {
	return LogEntry{Term: e.Term, Data: append([]byte(nil), e.Data...)}
}

func (n *RaftNode) LastLogIndex() uint64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	i, _ := n.lastLogLocked()
	return i
}

func (n *RaftNode) CommitIndex() uint64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.commitIndex
}
