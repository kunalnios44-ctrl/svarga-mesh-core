package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/consensus"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/controlplane"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/wal"
)

const version = "0.1.0"
const maxRequestBody = 1 << 20

type response struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version,omitempty"`
}

type apiError struct {
	Error string `json:"error"`
}

type leaseRequest struct {
	LeaseID        string   `json:"lease_id"`
	WorkloadID     string   `json:"workload_id"`
	ArtifactDigest string   `json:"artifact_digest"`
	TTLSeconds     int64    `json:"ttl_seconds"`
	EgressTargets  []string `json:"egress_targets"`
}

func (r leaseRequest) policyRequest() policy.Request {
	return policy.Request{
		LeaseID:        r.LeaseID,
		WorkloadID:     r.WorkloadID,
		ArtifactDigest: r.ArtifactDigest,
		TTL:            time.Duration(r.TTLSeconds) * time.Second,
		EgressTargets:  r.EgressTargets,
	}
}

type runtimeState struct {
	coordinator *controlplane.Coordinator
	raft        *consensus.RaftNode
	closeWAL    func() error
}

func (s *runtimeState) Close() error {
	if s == nil || s.closeWAL == nil {
		return nil
	}
	return s.closeWAL()
}

type consensusResponse struct {
	NodeID       string `json:"node_id"`
	Role         string `json:"role"`
	Term         uint64 `json:"term"`
	VotedFor     string `json:"voted_for,omitempty"`
	LastLogIndex uint64 `json:"last_log_index"`
	CommitIndex  uint64 `json:"commit_index"`
	Mode         string `json:"mode"`
}

func splitAllowlist(value string) map[string]bool {
	out := make(map[string]bool)
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out[item] = true
		}
	}
	return out
}

func newRuntime() (*runtimeState, error) {
	engine := &policy.Engine{
		MaxTTL:          15 * time.Minute,
		AllowedWorkload: splitAllowlist(os.Getenv("SVARGA_ALLOWED_WORKLOADS")),
		AllowedEgress:   splitAllowlist(os.Getenv("SVARGA_ALLOWED_EGRESS")),
	}
	nodeID := os.Getenv("SVARGA_NODE_ID")
	if nodeID == "" {
		nodeID = "svargad-local"
	}
	dataDir := os.Getenv("SVARGA_DATA_DIR")
	if dataDir == "" {
		dataDir = "/var/lib/svarga"
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	metaStore := consensus.NewMetaStore(filepath.Join(dataDir, "raft.meta"))
	logWAL, err := wal.Open(filepath.Join(dataDir, "raft.wal"))
	if err != nil {
		return nil, fmt.Errorf("open consensus WAL: %w", err)
	}
	raft, err := consensus.NewRaftNodeWithStorage(nodeID, metaStore, logWAL)
	if err != nil {
		_ = logWAL.Close()
		return nil, fmt.Errorf("restore consensus state: %w", err)
	}
	return &runtimeState{
		coordinator: controlplane.NewCoordinator(engine, &audit.Log{}),
		raft:        raft,
		closeWAL:    logWAL.Close,
	}, nil
}

func newHandler() http.Handler {
	state, err := newRuntime()
	if err != nil {
		panic(err)
	}
	return newHandlerWithRuntime(state)
}

func newHandlerWithRuntime(state *runtimeState) http.Handler {
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, status int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}
	method := func(w http.ResponseWriter, r *http.Request, expected string) bool {
		if r.Method != expected {
			w.Header().Set("Allow", expected)
			writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
			return false
		}
		return true
	}
	decode := func(w http.ResponseWriter, r *http.Request, dst any) bool {
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(dst); err != nil {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "invalid JSON request: " + err.Error()})
			return false
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "request must contain one JSON object"})
			return false
		}
		return true
	}
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if method(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, response{Status: "ok", Service: "svargad"})
		}
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		if method(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, response{Status: "ok", Service: "svargad", Version: version})
		}
	})
	mux.HandleFunc("/v1/policy/evaluate", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, http.MethodPost) {
			return
		}
		var input leaseRequest
		if !decode(w, r, &input) {
			return
		}
		if input.TTLSeconds <= 0 || input.TTLSeconds > 900 {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "ttl_seconds must be between 1 and 900"})
			return
		}
		eval, err := state.coordinator.Evaluate(input.policyRequest(), time.Now().UTC())
		status := http.StatusOK
		if err != nil {
			status = http.StatusForbidden
		}
		writeJSON(w, status, eval)
	})
	mux.HandleFunc("/v1/leases", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			items := state.coordinator.Leases()
			writeJSON(w, http.StatusOK, map[string]any{"leases": items, "count": len(items)})
		case http.MethodPost:
			var input leaseRequest
			if !decode(w, r, &input) {
				return
			}
			if input.TTLSeconds <= 0 || input.TTLSeconds > 900 {
				writeJSON(w, http.StatusBadRequest, apiError{Error: "ttl_seconds must be between 1 and 900"})
				return
			}
			item, eval, err := state.coordinator.Admit(input.policyRequest(), time.Now().UTC())
			if err != nil {
				status := http.StatusForbidden
				if eval.Reason == "INVALID_LEASE_ID" || eval.Reason == "DUPLICATE_LEASE_ID" {
					status = http.StatusConflict
				}
				writeJSON(w, status, map[string]any{"evaluation": eval, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{"lease": item, "evaluation": eval})
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
		}
	})
	mux.HandleFunc("/v1/audit", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, http.MethodGet) {
			return
		}
		records := state.coordinator.AuditRecords()
		writeJSON(w, http.StatusOK, map[string]any{"records": records, "count": len(records)})
	})
	mux.HandleFunc("/v1/consensus/status", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, http.MethodGet) {
			return
		}
		role := "FOLLOWER"
		switch state.raft.Role() {
		case consensus.Candidate:
			role = "CANDIDATE"
		case consensus.Leader:
			role = "LEADER"
		}
		writeJSON(w, http.StatusOK, consensusResponse{
			NodeID: state.raft.ID(), Role: role, Term: state.raft.Term(),
			VotedFor: state.raft.VotedFor(), LastLogIndex: state.raft.LastLogIndex(),
			CommitIndex: state.raft.CommitIndex(), Mode: "single-node-local",
		})
	})
	return mux
}

func runHTTPServer(ctx context.Context, server *http.Server) error {
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("HTTP server failed: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful HTTP shutdown failed: %w", err)
		}
		if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
		}
		return nil
	}
}

func run() error {
	addr := os.Getenv("SVARGA_HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	state, err := newRuntime()
	if err != nil {
		return fmt.Errorf("initialize control plane: %w", err)
	}
	server := &http.Server{Addr: addr, Handler: newHandlerWithRuntime(state), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	defer func() {
		if err := state.Close(); err != nil {
			log.Printf("close consensus WAL: %v", err)
		}
	}()

	log.Printf("starting svargad on %s", addr)
	return runHTTPServer(ctx, server)
}

func main() {
	if err := run(); err != nil {
		log.Printf("svargad: %v", err)
		os.Exit(1)
	}
}
