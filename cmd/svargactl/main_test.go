package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunLocalCommands(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{name: "version", args: []string{"version"}, want: "svargactl " + version},
		{name: "help", args: []string{"help"}, want: "Usage:"},
		{name: "no arguments", want: "Svarga Mesh Control CLI"},
		{name: "unknown", args: []string{"unknown"}, code: 2, want: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := runWithInput(tt.args, &stdout, &stderr, strings.NewReader("")); got != tt.code {
				t.Fatalf("run() = %d, want %d; stderr=%s", got, tt.code, stderr.String())
			}
			if !strings.Contains(stdout.String()+stderr.String(), tt.want) {
				t.Fatalf("output %q does not contain %q", stdout.String()+stderr.String(), tt.want)
			}
		})
	}
}

func TestRunQueriesDaemonEndpoints(t *testing.T) {
	var gotPolicy bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/consensus/status":
			if r.Method != http.MethodGet {
				t.Errorf("consensus method = %s", r.Method)
			}
			_, _ = w.Write([]byte(`{"role":"FOLLOWER"}`))
		case "/v1/leases":
			if r.Method != http.MethodGet {
				t.Errorf("leases method = %s", r.Method)
			}
			_, _ = w.Write([]byte(`{"leases":[],"count":0}`))
		case "/v1/audit":
			if r.Method != http.MethodGet {
				t.Errorf("audit method = %s", r.Method)
			}
			_, _ = w.Write([]byte(`{"records":[],"count":0}`))
		case "/v1/policy/evaluate":
			gotPolicy = true
			if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("unexpected policy request: %s %s", r.Method, r.Header.Get("Content-Type"))
			}
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Errorf("decode policy request: %v", err)
			}
			if input["workload_id"] != "worker" {
				t.Errorf("policy body = %v", input)
			}
			_, _ = w.Write([]byte(`{"decision":"ALLOW"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	for _, command := range [][]string{
		{"--server", server.URL, "consensus", "status"},
		{"--server", server.URL, "leases"},
		{"--server", server.URL, "audit"},
	} {
		var stdout, stderr bytes.Buffer
		if code := runWithInput(command, &stdout, &stderr, strings.NewReader("")); code != 0 {
			t.Fatalf("%v failed: %s", command, stderr.String())
		}
		if !json.Valid(bytes.TrimSpace(stdout.Bytes())) {
			t.Fatalf("%v returned invalid JSON: %s", command, stdout.String())
		}
	}
	var stdout, stderr bytes.Buffer
	input := `{"lease_id":"l1","workload_id":"worker"}`
	if code := runWithInput([]string{"--server", server.URL, "policy", "evaluate"}, &stdout, &stderr, strings.NewReader(input)); code != 0 {
		t.Fatalf("policy evaluate failed: %s", stderr.String())
	}
	if !gotPolicy {
		t.Fatal("policy endpoint was not called")
	}
}

func TestRunRejectsHTTPErrorAndInvalidServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"denied"}`, http.StatusForbidden)
	}))
	defer server.Close()
	var stdout, stderr bytes.Buffer
	if code := runWithInput([]string{"--server", server.URL, "audit"}, &stdout, &stderr, strings.NewReader("")); code != 1 || !strings.Contains(stderr.String(), "HTTP 403") {
		t.Fatalf("HTTP error result = %d, %q", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := runWithInput([]string{"--server", "not-a-url", "audit"}, &stdout, &stderr, strings.NewReader("")); code != 2 {
		t.Fatalf("invalid URL result = %d, want 2", code)
	}
}
