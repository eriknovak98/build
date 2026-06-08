// Package runner — remote runner (2026).
//
// A pipe.yaml may declare per-job `runner: <host>`.
// The host is a machine running `cloudpipe agent`;
// the job is shipped as a tar (script + cache +
// workdir), executed there, and the result tar
// comes back.
//
// Transport: the agent exposes one HTTP endpoint
// (POST /run). No long-lived connection, no
// service discovery — the host is a literal
// string in the pipe. Boring on purpose: the
// second AZ's machine is one line of config, not
// a cluster.
package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RemoteResult is what the agent answers with.
type RemoteResult struct {
	ExitCode int    `json:"exit_code"`
	Stderr   string `json:"stderr,omitempty"`
	Seconds  float64 `json:"seconds"`
}

// RunRemote ships the job tar to host and waits.
// The caller has already built the tar (the same
// tar the container backend uses).
func RunRemote(host string, jobTar []byte,
	timeout time.Duration) (*RemoteResult, error) {
	client := &http.Client{Timeout: timeout}
	u := "http://" + host + "/run"
	res, err := client.Post(u, "application/x-tar",
		bytes.NewReader(jobTar))
	if err != nil {
		return nil, fmt.Errorf("remote %s: %w", host, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("remote %s: %s: %s",
			host, res.Status, body)
	}
	var out RemoteResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
