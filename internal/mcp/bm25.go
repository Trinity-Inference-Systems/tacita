// Package mcp implements a local, strictly read-only Model Context Protocol
// (MCP) server over stdio JSON-RPC 2.0 exposing Tacita's dictation history and
// saved meeting transcripts with Okapi BM25 full-text search.
package mcp

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Document is one searchable transcript (a history dictation or a meeting note).
type Document struct {
	ID      string  // "history:<key>" or "meeting:<filename>"
	Source  string  // "history" | "meeting"
	Title   string  // meeting title or mode/timestamp label
	Date    string  // RFC3339 timestamp when available
	Text    string  // full plain/markdown text
	TS      float64 // unix seconds for recency tie-breaking
}

// SearchHit is one BM25-ranked result with a contextual excerpt.
type SearchHit struct {
	ID      string  `json:"id"`
	Source  string  `json:"source"`
	Title   string  `json:"title"`
	Date    string  `json:"date,omitempty"`
	Score   float64 `json:"score"`
	Snippet string  `json:"snippet"`
}

// tokenize lowercases and splits s into indexable alphanumeric tokens.
func tokenize(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' {
			cur.WriteRune(unicode.ToLower(r))
		} else {
			flush()
		}
	}
	flush()
	return out
}

// SearchBM25 ranks docs against query using Okapi BM25 (k1=1.5, b=0.75) and
// returns up to limit positive-scoring hits ordered by descending score, then
// newest timestamp.
func SearchBM25(docs []Document, query string, limit int) []SearchHit {
	qTerms := uniqueTokens(tokenize(query))
	if len(qTerms) == 0 || len(docs) == 0 {
		return nil
	}
	if limit <= 0 {
		limit = 10
	}

	const (
		k1 = 1.5
		b  = 0.75
	)

	n := len(docs)
	docLens := make([]int, n)
	docTFs := make([]map[string]int, n)
	df := make(map[string]int, len(qTerms))
	totalLen := 0

	qSet := make(map[string]bool, len(qTerms))
	for _, qt := range qTerms {
		qSet[qt] = true
	}

	for i, d := range docs {
		toks := tokenize(d.Title + " " + d.Text)
		docLens[i] = len(toks)
		totalLen += len(toks)
		tf := make(map[string]int)
		for _, tok := range toks {
			if qSet[tok] {
				tf[tok]++
			}
		}
		for qt := range tf {
			df[qt]++
		}
		docTFs[i] = tf
	}

	avgDL := float64(totalLen) / float64(n)
	if avgDL <= 0 {
		avgDL = 1
	}

	var hits []SearchHit
	for i, d := range docs {
		tf := docTFs[i]
		if len(tf) == 0 {
			continue
		}
		dl := float64(docLens[i])
		score := 0.0
		for _, qt := range qTerms {
			f := float64(tf[qt])
			if f == 0 {
				continue
			}
			// Robertson-Sparck Jones IDF with +1 smoothing so rare & common corpus sizes stay positive.
			idf := math.Log(1.0 + (float64(n)-float64(df[qt])+0.5)/(float64(df[qt])+0.5))
			denom := f + k1*(1.0-b+b*(dl/avgDL))
			score += idf * (f * (k1 + 1.0)) / denom
		}
		if score <= 0 {
			continue
		}
		hits = append(hits, SearchHit{
			ID:      d.ID,
			Source:  d.Source,
			Title:   d.Title,
			Date:    d.Date,
			Score:   math.Round(score*1000) / 1000,
			Snippet: extractSnippet(d.Text, qTerms, 240),
		})
	}

	// Sort by BM25 score descending, then newest first.
	tsByID := make(map[string]float64, len(docs))
	for _, d := range docs {
		tsByID[d.ID] = d.TS
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return tsByID[hits[i].ID] > tsByID[hits[j].ID]
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func uniqueTokens(toks []string) []string {
	seen := make(map[string]bool, len(toks))
	var out []string
	for _, t := range toks {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// extractSnippet returns a ~maxChars single-line excerpt centered around the
// earliest query term match in text.
func extractSnippet(text string, qTerms []string, maxChars int) string {
	clean := strings.Join(strings.Fields(text), " ")
	runes := []rune(clean)
	if len(runes) <= maxChars {
		return clean
	}
	low := strings.ToLower(clean)
	bestByte := -1
	for _, qt := range qTerms {
		if idx := strings.Index(low, qt); idx >= 0 && (bestByte < 0 || idx < bestByte) {
			bestByte = idx
		}
	}
	startRune := 0
	if bestByte > 0 {
		runePos := len([]rune(clean[:bestByte]))
		startRune = max(0, runePos-maxChars/3)
	}
	endRune := min(len(runes), startRune+maxChars)
	if endRune-startRune < maxChars && startRune > 0 {
		startRune = max(0, endRune-maxChars)
	}
	prefix, suffix := "", ""
	if startRune > 0 {
		prefix = "…"
	}
	if endRune < len(runes) {
		suffix = "…"
	}
	return prefix + strings.TrimSpace(string(runes[startRune:endRune])) + suffix
}
