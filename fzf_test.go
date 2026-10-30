package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeFzf installs a shell script named fzf at the front of PATH.
func fakeFzf(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "fzf")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestPickWithFzfSelects(t *testing.T) {
	fakeFzf(t, `sed -n '2p'`)
	idx, handled := pickWithFzf([]string{"first", "second", "third"}, "Pick> ")
	if !handled || idx != 1 {
		t.Fatalf("got idx=%d handled=%v", idx, handled)
	}
}

func TestPickWithFzfInputLines(t *testing.T) {
	capture := filepath.Join(t.TempDir(), "input")
	fakeFzf(t, `cat > "$FZF_CAPTURE"; head -n 1 "$FZF_CAPTURE"`)
	t.Setenv("FZF_CAPTURE", capture)

	labels := []string{dim("fix bug") + "  " + dim("/p"), "second\tlabel"}
	if idx, handled := pickWithFzf(labels, "Pick> "); !handled || idx != 0 {
		t.Fatalf("got idx=%d handled=%v", idx, handled)
	}

	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d input lines", len(lines))
	}
	fields := strings.Split(lines[0], "\t")
	if len(fields) != 2 {
		t.Fatalf("want 2 tab-separated fields, got %d: %q", len(fields), lines[0])
	}
	if fields[0] != "0" || fields[1] != labels[0] {
		t.Fatalf("unexpected fields: %q", fields)
	}
	if got := strings.Count(lines[1], "\t"); got != 1 {
		t.Fatalf("tabs in a label must be flattened, got %d delimiters", got)
	}
}

func TestPickWithFzfExitCodes(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		handled bool
	}{
		{"cancel", `exit 130`, true},
		{"no match", `exit 1`, true},
		{"error falls back", `exit 2`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeFzf(t, tt.body)
			idx, handled := pickWithFzf([]string{"a"}, "Pick> ")
			if idx != -1 || handled != tt.handled {
				t.Fatalf("got idx=%d handled=%v", idx, handled)
			}
		})
	}
}

func TestPickWithFzfUnavailable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if idx, handled := pickWithFzf([]string{"a"}, "Pick> "); idx != -1 || handled {
		t.Fatalf("got idx=%d handled=%v", idx, handled)
	}
}

func TestChooseSessionPrefersFzf(t *testing.T) {
	claudeDir := t.TempDir()
	projectsDir := filepath.Join(claudeDir, "projects")
	writeSession(t, projectsDir, "-p", "old", []string{
		`{"type":"user","cwd":"/p","message":{"content":"old one"}}`,
	}, time.Now().Add(-2*time.Hour))
	writeSession(t, projectsDir, "-p", "new", []string{
		`{"type":"user","cwd":"/p","message":{"content":"new one"}}`,
	}, time.Now().Add(-time.Hour))

	fakeFzf(t, `head -n 1`) // first input line is the newest session
	s := chooseSession(claudeDir, "/home/u", "/p")
	if s == nil || s.ID != "new" {
		t.Fatalf("got %+v", s)
	}
}
