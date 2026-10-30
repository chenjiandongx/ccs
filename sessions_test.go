package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeSession(t *testing.T, projectsDir, projectDir, id string, lines []string, modTime time.Time) {
	t.Helper()
	dir := filepath.Join(projectsDir, projectDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var b string
	for _, l := range lines {
		b += l + "\n"
	}
	p := filepath.Join(dir, id+".jsonl")
	if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, modTime, modTime); err != nil {
		t.Fatal(err)
	}
}

func TestListSessions(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	new := time.Now().Add(-1 * time.Hour)

	writeSession(t, dir, "-home-u-proj-a", "aaa",
		[]string{
			`{"type":"user","cwd":"/home/u/proj-a","message":{"role":"user","content":"fix login bug"}}`,
		}, old)
	writeSession(t, dir, "-home-u-proj-b", "bbb",
		[]string{
			`{"cwd":"/home/u/proj-b"}`,
			`{"type":"summary","summary":"Refactor parser"}`,
			`{"type":"user","message":{"role":"user","content":"<local-command-stdout>ignored</local-command-stdout>"}}`,
		}, new)

	t.Run("sorted newest first, summary preferred, boilerplate skipped", func(t *testing.T) {
		got, err := listSessions(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d sessions", len(got))
		}
		if got[0].ID != "bbb" || got[0].Title != "Refactor parser" || got[0].CWD != "/home/u/proj-b" {
			t.Fatalf("newest = %+v", got[0])
		}
		if got[1].Title != "fix login bug" {
			t.Fatalf("oldest title = %q", got[1].Title)
		}
	})

	t.Run("scope keeps only sessions in that directory", func(t *testing.T) {
		got, _ := listSessions(dir, "/home/u/proj-a")
		if len(got) != 1 || got[0].ID != "aaa" {
			t.Fatalf("scoped: %+v", got)
		}
		got, _ = listSessions(dir, "/home/u/nowhere")
		if len(got) != 0 {
			t.Fatalf("expected no matches, got %+v", got)
		}
	})
}

func TestFindSession(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, "-home-u-proj-a", "aaa",
		[]string{
			`{"type":"user","cwd":"/home/u/proj-a","message":{"role":"user","content":"hi"}}`,
		}, time.Now())

	if s := findSession(dir, "aaa"); s == nil || s.ID != "aaa" || s.CWD != "/home/u/proj-a" {
		t.Fatalf("found %+v", s)
	}
	for _, id := range []string{"missing", "", "../aaa", "a/b"} {
		if s := findSession(dir, id); s != nil {
			t.Fatalf("id %q: expected nil, got %+v", id, s)
		}
	}
}

func TestSessionLabel(t *testing.T) {
	s := Session{Title: "t", CWD: "/home/ux", Mod: time.Now()}
	if got := sessionLabel(s, "/home/u"); strings.Contains(got, "~") {
		t.Fatalf("sibling path under a home prefix must stay absolute: %q", got)
	}
	s.CWD = "/home/u/proj"
	if got := sessionLabel(s, "/home/u"); !strings.Contains(got, "~/proj") {
		t.Fatalf("path under home must shorten to ~: %q", got)
	}
	s.Mod = time.Now().Add(-90 * time.Minute)
	if got := sessionLabel(s, "/home/u"); !strings.HasPrefix(got, dim(fmt.Sprintf("%-10s", "1h ago"))) {
		t.Fatalf("age must lead the label: %q", got)
	}
}

func TestUserText(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"string content", `"hello world"`, "hello world"},
		{"text block", `[{"type":"text","text":"block text"}]`, "block text"},
		{"skips tool_result blocks", `[{"type":"tool_result","content":"x"}]`, ""},
		{"skips caveat boilerplate", `"Caveat: local command"`, ""},
		{"skips command stdout", `"<local-command-stdout>ok</local-command-stdout>"`, ""},
		{"collapses newlines and truncates", `"` + `one\ntwo\n` + repeat('x', 100) + `"`, "one two " + repeat('x', 72) + "…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := userText([]byte(tt.raw)); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func repeat(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
