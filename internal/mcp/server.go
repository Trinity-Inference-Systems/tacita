package mcp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gitlab.com/integral-inference/tacita/internal/history"
	"gitlab.com/integral-inference/tacita/internal/meeting"
)

const (
	// ProtocolVersion is the MCP specification version advertised during initialize.
	ProtocolVersion = "2024-11-05"
	maxTranscript   = 2 << 20 // 2 MiB read cap per meeting note
)

// Server serves strictly read-only MCP requests over newline-delimited JSON-RPC 2.0.
type Server struct {
	HistoryPath string
	MeetingsDir string
	Version     string
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// Serve reads JSON-RPC requests line by line from in and writes responses to out
// until EOF. Notifications (requests without an id) produce no output.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}
		resp := s.handle(req)
		if resp == nil {
			continue
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *Server) handle(req rpcRequest) *rpcResponse {
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"
	switch req.Method {
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "initialize":
		ver := s.Version
		if ver == "" {
			ver = "dev"
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "tacita",
					"version": ver,
				},
			},
		}
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": s.tools()},
		}
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		res, err := s.callTool(params.Name, params.Arguments)
		if err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: toolResult{
					Content: []toolContent{{Type: "text", Text: err.Error()}},
					IsError: true,
				},
			}
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: res}
	default:
		if isNotification {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *Server) tools() []toolSpec {
	return []toolSpec{
		{
			Name:        "list_history",
			Description: "List recent local Tacita dictations (newest first, read-only).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "integer", "description": "Maximum entries to return (default 20, max 200)."},
					"mode":  map[string]any{"type": "string", "description": "Optional filter: dictation, raw, or collaborative."},
				},
			},
		},
		{
			Name:        "list_meetings",
			Description: "List saved local Tacita meeting transcripts (newest first, read-only).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "integer", "description": "Maximum meeting notes to return (default 20, max 200)."},
				},
			},
		},
		{
			Name:        "search_transcripts",
			Description: "Full-text BM25 search across local Tacita dictation history and meeting transcripts.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string", "description": "Search query keywords."},
					"source": map[string]any{"type": "string", "enum": []string{"all", "history", "meetings"}, "description": "Limit search to history, meetings, or all (default all)."},
					"limit":  map[string]any{"type": "integer", "description": "Maximum results to return (default 10, max 50)."},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "get_transcript",
			Description: "Read the full text of one dictation (history:<id>) or meeting note (meeting:<filename.md>).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string", "description": "Document ID from list_history, list_meetings, or search_transcripts."},
				},
				"required": []string{"id"},
			},
		},
	}
}

func (s *Server) callTool(name string, rawArgs json.RawMessage) (toolResult, error) {
	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage("{}")
	}
	switch name {
	case "list_history":
		var args struct {
			Limit int    `json:"limit"`
			Mode  string `json:"mode"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolResult{}, fmt.Errorf("invalid arguments: %w", err)
		}
		limit := clampLimit(args.Limit, 20, 200)
		entries, err := s.readHistory()
		if err != nil {
			return toolResult{}, err
		}
		type item struct {
			ID   string `json:"id"`
			Date string `json:"date"`
			Mode string `json:"mode,omitempty"`
			Text string `json:"text"`
		}
		out := make([]item, 0, min(limit, len(entries)))
		modeFilter := strings.ToLower(strings.TrimSpace(args.Mode))
		for _, e := range entries {
			if modeFilter != "" && !strings.EqualFold(e.Mode, modeFilter) {
				continue
			}
			out = append(out, item{
				ID:   fmt.Sprintf("history:%d", e.Key()),
				Date: formatUnix(e.TS),
				Mode: e.Mode,
				Text: e.Text,
			})
			if len(out) >= limit {
				break
			}
		}
		return jsonToolResult(map[string]any{"entries": out, "count": len(out)})

	case "list_meetings":
		var args struct {
			Limit int `json:"limit"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolResult{}, fmt.Errorf("invalid arguments: %w", err)
		}
		limit := clampLimit(args.Limit, 20, 200)
		docs, err := s.readMeetings(limit)
		if err != nil {
			return toolResult{}, err
		}
		type item struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Date    string `json:"date,omitempty"`
			Preview string `json:"preview"`
		}
		out := make([]item, 0, len(docs))
		for _, d := range docs {
			out = append(out, item{
				ID:      d.ID,
				Title:   d.Title,
				Date:    d.Date,
				Preview: extractSnippet(d.Text, nil, 180),
			})
		}
		return jsonToolResult(map[string]any{"meetings": out, "count": len(out)})

	case "search_transcripts":
		var args struct {
			Query  string `json:"query"`
			Source string `json:"source"`
			Limit  int    `json:"limit"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolResult{}, fmt.Errorf("invalid arguments: %w", err)
		}
		if strings.TrimSpace(args.Query) == "" {
			return toolResult{}, errors.New("query must not be empty")
		}
		source := strings.ToLower(strings.TrimSpace(args.Source))
		if source == "" {
			source = "all"
		}
		if source != "all" && source != "history" && source != "meetings" {
			return toolResult{}, fmt.Errorf("source must be all, history, or meetings (got %q)", args.Source)
		}
		limit := clampLimit(args.Limit, 10, 50)
		var docs []Document
		if source == "all" || source == "history" {
			entries, err := s.readHistory()
			if err != nil {
				return toolResult{}, err
			}
			for _, e := range entries {
				docs = append(docs, Document{
					ID:     fmt.Sprintf("history:%d", e.Key()),
					Source: "history",
					Title:  "Dictation (" + formatUnix(e.TS) + ")",
					Date:   formatUnix(e.TS),
					Text:   e.Text,
					TS:     e.TS,
				})
			}
		}
		if source == "all" || source == "meetings" {
			mdocs, err := s.readMeetings(0)
			if err != nil {
				return toolResult{}, err
			}
			docs = append(docs, mdocs...)
		}
		hits := SearchBM25(docs, args.Query, limit)
		if hits == nil {
			hits = []SearchHit{}
		}
		return jsonToolResult(map[string]any{"query": args.Query, "hits": hits, "count": len(hits)})

	case "get_transcript":
		var args struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return toolResult{}, fmt.Errorf("invalid arguments: %w", err)
		}
		doc, err := s.getDocument(strings.TrimSpace(args.ID))
		if err != nil {
			return toolResult{}, err
		}
		return jsonToolResult(map[string]any{
			"id":     doc.ID,
			"source": doc.Source,
			"title":  doc.Title,
			"date":   doc.Date,
			"text":   doc.Text,
		})

	default:
		return toolResult{}, fmt.Errorf("unknown tool: %s", name)
	}
}

func (s *Server) readHistory() ([]history.Entry, error) {
	if s.HistoryPath == "" {
		return nil, nil
	}
	log := &history.Log{Path: s.HistoryPath}
	return log.List(0)
}

func (s *Server) readMeetings(limit int) ([]Document, error) {
	if s.MeetingsDir == "" {
		return nil, nil
	}
	files, err := meeting.Notes(s.MeetingsDir)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(files) > limit {
		files = files[:limit]
	}
	out := make([]Document, 0, len(files))
	for _, p := range files {
		doc, err := loadMeetingFile(p)
		if err != nil {
			continue
		}
		out = append(out, doc)
	}
	return out, nil
}

func (s *Server) getDocument(id string) (Document, error) {
	switch {
	case strings.HasPrefix(id, "history:"):
		keyStr := strings.TrimPrefix(id, "history:")
		key, err := strconv.ParseInt(keyStr, 10, 64)
		if err != nil {
			return Document{}, fmt.Errorf("invalid history id: %s", id)
		}
		entries, err := s.readHistory()
		if err != nil {
			return Document{}, err
		}
		for _, e := range entries {
			if e.Key() == key {
				return Document{
					ID:     fmt.Sprintf("history:%d", e.Key()),
					Source: "history",
					Title:  "Dictation (" + formatUnix(e.TS) + ")",
					Date:   formatUnix(e.TS),
					Text:   e.Text,
					TS:     e.TS,
				}, nil
			}
		}
		return Document{}, fmt.Errorf("history entry not found: %s", id)

	case strings.HasPrefix(id, "meeting:"):
		name := strings.TrimPrefix(id, "meeting:")
		if name == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || !strings.HasSuffix(name, ".md") {
			return Document{}, errors.New("invalid meeting transcript id")
		}
		if s.MeetingsDir == "" {
			return Document{}, errors.New("meetings directory not configured")
		}
		path := filepath.Join(s.MeetingsDir, name)
		return loadMeetingFile(path)

	default:
		return Document{}, errors.New(`id must start with "history:" or "meeting:"`)
	}
}

func loadMeetingFile(path string) (Document, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return Document{}, err
	}
	if fi.IsDir() || fi.Size() > maxTranscript {
		return Document{}, errors.New("meeting note unreadable or too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	text := string(data)
	base := filepath.Base(path)
	title := strings.TrimSuffix(base, ".md")
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "# ") {
			title = strings.TrimSpace(strings.TrimPrefix(line, "# "))
			break
		}
	}
	ts := float64(fi.ModTime().Unix())
	return Document{
		ID:     "meeting:" + base,
		Source: "meeting",
		Title:  title,
		Date:   fi.ModTime().UTC().Format(time.RFC3339),
		Text:   text,
		TS:     ts,
	}, nil
}

func formatUnix(ts float64) string {
	if ts <= 0 {
		return ""
	}
	sec := int64(ts)
	return time.Unix(sec, 0).UTC().Format(time.RFC3339)
}

func clampLimit(v, def, maxVal int) int {
	if v <= 0 {
		return def
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func jsonToolResult(v any) (toolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Content: []toolContent{{Type: "text", Text: string(data)}},
	}, nil
}
