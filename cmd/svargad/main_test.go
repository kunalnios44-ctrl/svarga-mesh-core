package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/consensus"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/controlplane"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
)

const testDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func testHandler() http.Handler {
	engine := &policy.Engine{
		MaxTTL:          15 * time.Minute,
		AllowedWorkload: map[string]bool{"worker-a": true},
		AllowedEgress:   map[string]bool{"registry.internal:443": true},
	}
	return newHandlerWithRuntime(&runtimeState{
		coordinator: controlplane.NewCoordinator(engine, &audit.Log{}),
		raft:        consensus.NewRaftNode("test-node"),
	})
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestPolicyEvaluateEndpointAllowAndDeny(t *testing.T) {
	handler := testHandler()
	body := `{"lease_id":"policy-1","workload_id":"worker-a","artifact_digest":"` + testDigest + `","ttl_seconds":60,"egress_targets":["registry.internal:443"]}`
	allowed := request(t, handler, http.MethodPost, "/v1/policy/evaluate", body)
	if allowed.Code != http.StatusOK {
		t.Fatalf("allow status = %d, body=%s", allowed.Code, allowed.Body)
	}
	var result policy.Evaluation
	if err := json.Unmarshal(allowed.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Decision != policy.DecisionAllow || result.CapabilityTok == "" {
		t.Fatalf("unexpected policy result: %+v", result)
	}
	denied := request(t, handler, http.MethodPost, "/v1/policy/evaluate", `{"lease_id":"policy-2","workload_id":"untrusted","artifact_digest":"`+testDigest+`","ttl_seconds":60}`)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("deny status = %d, want 403", denied.Code)
	}
}

func TestLeaseEndpointCreateListAndRejectDuplicate(t *testing.T) {
	handler := testHandler()
	body := `{"lease_id":"lease-api-1","workload_id":"worker-a","artifact_digest":"` + testDigest + `","ttl_seconds":60,"egress_targets":["registry.internal:443"]}`
	created := request(t, handler, http.MethodPost, "/v1/leases", body)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", created.Code, created.Body)
	}
	listed := request(t, handler, http.MethodGet, "/v1/leases", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("list status = %d, body=%s", listed.Code, listed.Body)
	}
	var list struct {
		Leases []map[string]any `json:"leases"`
		Count  int              `json:"count"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.Count != 1 || len(list.Leases) != 1 || list.Leases[0]["id"] != "lease-api-1" {
		t.Fatalf("unexpected lease list: %+v", list)
	}
	duplicate := request(t, handler, http.MethodPost, "/v1/leases", body)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409", duplicate.Code)
	}
}

func TestAuditAndConsensusEndpoints(t *testing.T) {
	handler := testHandler()
	body := `{"lease_id":"audit-1","workload_id":"worker-a","artifact_digest":"` + testDigest + `","ttl_seconds":60}`
	if rec := request(t, handler, http.MethodPost, "/v1/leases", body); rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", rec.Code, rec.Body)
	}
	auditResponse := request(t, handler, http.MethodGet, "/v1/audit", "")
	if auditResponse.Code != http.StatusOK {
		t.Fatalf("audit status = %d", auditResponse.Code)
	}
	var auditBody struct {
		Count int `json:"count"`
	}
	if err := json.Unmarshal(auditResponse.Body.Bytes(), &auditBody); err != nil {
		t.Fatal(err)
	}
	if auditBody.Count != 1 {
		t.Fatalf("audit count = %d, want 1", auditBody.Count)
	}
	consensusResponse := request(t, handler, http.MethodGet, "/v1/consensus/status", "")
	if consensusResponse.Code != http.StatusOK {
		t.Fatalf("consensus status = %d", consensusResponse.Code)
	}
	var consensusBody map[string]any
	if err := json.Unmarshal(consensusResponse.Body.Bytes(), &consensusBody); err != nil {
		t.Fatal(err)
	}
	if consensusBody["node_id"] != "test-node" || consensusBody["role"] != "FOLLOWER" || consensusBody["mode"] != "single-node-local" {
		t.Fatalf("unexpected consensus status: %v", consensusBody)
	}
}

func TestEndpointsRejectMethodsAndMalformedPayloads(t *testing.T) {
	handler := testHandler()
	if rec := request(t, handler, http.MethodPut, "/v1/leases", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status = %d", rec.Code)
	}
	if rec := request(t, handler, http.MethodPost, "/v1/leases", "{"); rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed status = %d", rec.Code)
	}
}

func TestHealthAndVersionEndpoints(t *testing.T) {
	handler := testHandler()
	for _, path := range []string{"/healthz", "/version"} {
		if rec := request(t, handler, http.MethodGet, path, ""); rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
	}
}

func TestUnknownEndpointReturnsNotFound(t *testing.T) {
	rec := request(t, newHandler(), http.MethodGet, "/readyz", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRunHTTPServerReturnsListenFailure(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve test port: %v", err)
	}
	defer occupied.Close()

	server := &http.Server{
		Addr:    occupied.Addr().String(),
		Handler: http.NewServeMux(),
	}
	err = runHTTPServer(context.Background(), server)
	if err == nil {
		t.Fatal("runHTTPServer() error = nil, want listen failure for occupied port")
	}
	var netErr *net.OpError
	if !errors.As(err, &netErr) {
		t.Fatalf("runHTTPServer() error = %T %v, want wrapped *net.OpError", err, err)
	}
}


func TestRuntimePersistsConsensusMetadataAcrossRestart(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("SVARGA_DATA_DIR", dataDir)
	t.Setenv("SVARGA_NODE_ID", "durable-test-node")

	first, err := newRuntime()
	if err != nil {
		t.Fatalf("first runtime: %v", err)
	}
	if err := first.raft.BecomeCandidate(); err != nil {
		t.Fatalf("become candidate: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first runtime: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dataDir, "raft.meta")); err != nil {
		t.Fatalf("consensus metadata file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "raft.wal")); err != nil {
		t.Fatalf("consensus WAL file: %v", err)
	}

	second, err := newRuntime()
	if err != nil {
		t.Fatalf("restart runtime: %v", err)
	}
	defer second.Close()
	if got := second.raft.Term(); got != 1 {
		t.Fatalf("restored term = %d, want 1", got)
	}
	if got := second.raft.VotedFor(); got != "durable-test-node" {
		t.Fatalf("restored vote = %q, want durable-test-node", got)
	}
	if got := second.raft.Role(); got != consensus.Follower {
		t.Fatalf("restored role = %v, want follower after restart", got)
	}
}
