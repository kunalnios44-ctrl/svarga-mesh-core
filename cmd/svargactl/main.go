package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const version = "0.1.0"

func run(args []string, stdout, stderr io.Writer) int {
	return runWithInput(args, stdout, stderr, os.Stdin)
}

func runWithInput(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	flags := flag.NewFlagSet("svargactl", flag.ContinueOnError)
	flags.SetOutput(stderr)
	server := flags.String("server", defaultServerURL(), "svargad base URL")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	args = flags.Args()
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "svargactl %s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "status":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "usage: svargactl [--server URL] status")
			return 2
		}
		return requestJSON(http.MethodGet, *server, "/v1/consensus/status", nil, stdout, stderr)
	case "consensus":
		if len(args) != 2 || args[1] != "status" {
			fmt.Fprintln(stderr, "usage: svargactl [--server URL] consensus status")
			return 2
		}
		return requestJSON(http.MethodGet, *server, "/v1/consensus/status", nil, stdout, stderr)
	case "leases":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "usage: svargactl [--server URL] leases")
			return 2
		}
		return requestJSON(http.MethodGet, *server, "/v1/leases", nil, stdout, stderr)
	case "audit":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "usage: svargactl [--server URL] audit")
			return 2
		}
		return requestJSON(http.MethodGet, *server, "/v1/audit", nil, stdout, stderr)
	case "policy":
		if len(args) != 2 || args[1] != "evaluate" {
			fmt.Fprintln(stderr, "usage: svargactl [--server URL] policy evaluate < request.json")
			return 2
		}
		body, err := io.ReadAll(io.LimitReader(stdin, 1<<20+1))
		if err != nil {
			fmt.Fprintf(stderr, "read policy request: %v\n", err)
			return 1
		}
		if len(body) == 0 || len(body) > 1<<20 {
			fmt.Fprintln(stderr, "policy request must contain between 1 byte and 1 MiB of JSON on stdin")
			return 2
		}
		if !json.Valid(body) {
			fmt.Fprintln(stderr, "policy request on stdin is not valid JSON")
			return 2
		}
		return requestJSON(http.MethodPost, *server, "/v1/policy/evaluate", bytes.NewReader(body), stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func defaultServerURL() string {
	if value := os.Getenv("SVARGA_SERVER_URL"); value != "" {
		return value
	}
	return "http://127.0.0.1:8080"
}

func requestJSON(method, baseURL, path string, body io.Reader, stdout, stderr io.Writer) int {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		fmt.Fprintln(stderr, "invalid server URL; expected an absolute URL such as http://127.0.0.1:8080")
		return 2
	}
	req, err := http.NewRequest(method, parsed.String()+path, body)
	if err != nil {
		fmt.Fprintf(stderr, "create request: %v\n", err)
		return 1
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "connect to svargad: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil {
		fmt.Fprintf(stderr, "read daemon response: %v\n", err)
		return 1
	}
	if len(data) > 1<<20 {
		fmt.Fprintln(stderr, "daemon response exceeded 1 MiB")
		return 1
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		fmt.Fprintf(stderr, "svargad returned HTTP %d: %s\n", resp.StatusCode, strings.TrimSpace(string(data)))
		return 1
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, data, "", "  ") == nil {
		data = pretty.Bytes()
	}
	if _, err := stdout.Write(append(data, '\n')); err != nil {
		fmt.Fprintf(stderr, "write response: %v\n", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Svarga Mesh Control CLI")
	fmt.Fprintln(w, "Usage: svargactl [--server URL] <command>")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  consensus status   Query Raft/control-plane status")
	fmt.Fprintln(w, "  status             Alias for consensus status")
	fmt.Fprintln(w, "  leases             List admitted leases")
	fmt.Fprintln(w, "  audit              List audit records")
	fmt.Fprintln(w, "  policy evaluate    Evaluate JSON read from stdin")
	fmt.Fprintln(w, "  version            Print CLI version")
	fmt.Fprintln(w, "Server URL: --server URL or SVARGA_SERVER_URL (default http://127.0.0.1:8080)")
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
