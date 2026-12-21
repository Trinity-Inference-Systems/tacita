package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/history"
)

func TestMCPServerEndToEndBM25AndReadOnlySafety(t *testing.T) {
	tmp := t.TempDir()
	histPath := filepath.Join(tmp, "history.jsonl")
	meetDir := filepath.Join(tmp, "meetings")
	if err := os.MkdirAll(meetDir, 0o700); err != nil {
		t.Fatal(err)
	}

	h := &history.Log{Path: histPath}
	if err := h.Append("Deploy the Parakeet MXFP4 GGUF model to iPhone 17 Pro", "dictation"); err != nil {
		t.Fatal(err)
	}
	if err := h.Append("Pick up oat milk and espresso beans on the way home", "dictation"); err != nil {
		t.Fatal(err)
	}
	meetingBody := "# Meeting · Q4 Launch\n\n## Transcript\n\n[00:00:05–00:00:12] Speaker 1: We verified Parakeet hits 3.87 percent WER on FLEURS and 144 MB peak RAM.\n"
	if err := os.WriteFile(filepath.Join(meetDir, "2026-12-21-090000.md"), []byte(meetingBody), 0o600); err != nil {
		t.Fatal(err)
	}

	srv := &Server{HistoryPath: histPath, MeetingsDir: meetDir, Version: "test"}
	reqs := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_transcripts","arguments":{"query":"Parakeet FLEURS WER"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_transcript","arguments":{"id":"meeting:2026-12-21-090000.md"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_transcript","arguments":{"id":"meeting:../history.jsonl"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(reqs), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 { // notification produces no response
		t.Fatalf("expected 5 responses, got %d:\n%s", len(lines), out.String())
	}

	// Verify search_transcripts ranked the meeting note first (matched all 3 terms).
	var searchResp struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &searchResp); err != nil {
		t.Fatal(err)
	}
	if searchResp.Result.IsError || len(searchResp.Result.Content) == 0 {
		t.Fatalf("search_transcripts failed: %+v", searchResp)
	}
	var payload struct {
		Hits []SearchHit `json:"hits"`
	}
	if err := json.Unmarshal([]byte(searchResp.Result.Content[0].Text), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Hits) < 2 {
		t.Fatalf("expected >=2 hits for Parakeet query, got %+v", payload.Hits)
	}
	if payload.Hits[0].ID != "meeting:2026-12-21-090000.md" {
		t.Fatalf("expected meeting note ranked #1 by BM25, got %+v", payload.Hits)
	}

	// Verify get_transcript returned full meeting text.
	var getResp struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[3]), &getResp); err != nil {
		t.Fatal(err)
	}
	if getResp.Result.IsError || !strings.Contains(getResp.Result.Content[0].Text, "3.87 percent WER") {
		t.Fatalf("unexpected get_transcript result: %+v", getResp)
	}

	// Verify path traversal is strictly blocked.
	var travResp struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[4]), &travResp); err != nil {
		t.Fatal(err)
	}
	if !travResp.Result.IsError {
		t.Fatalf("path traversal should have returned tool error, got %+v", travResp)
	}
}
