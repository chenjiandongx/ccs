package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Session is one Claude Code conversation, backed by a JSONL file under
// <claude config>/projects.
type Session struct {
	ID    string // session uuid (= file name without .jsonl)
	Title string
	CWD   string
	Mod   time.Time
}

// chooseSession lists sessions (newest first) and lets the user pick one
// interactively, preferring fzf and falling back to a numbered menu. A
// non-empty scope limits sessions to that working directory. Returns nil when
// the user cancels.
func chooseSession(claudeDir, home, scope string) *Session {
	sessions, err := listSessions(filepath.Join(claudeDir, "projects"), scope)
	if err != nil {
		die(err.Error())
	}
	if len(sessions) == 0 {
		if scope != "" {
			die("no sessions in " + scope)
		}
		die("no sessions found under " + filepath.Join(claudeDir, "projects"))
	}

	labels := make([]string, len(sessions))
	for i, s := range sessions {
		labels[i] = sessionLabel(s, home)
	}
	idx, handled := pickWithFzf(labels, "Select a session> ")
	if !handled {
		searches := make([]string, len(sessions))
		for i, s := range sessions {
			searches[i] = sessionSearch(s)
		}
		idx = pickInteractiveSearch(labels, searches, "Select a session (number or filter, q to cancel)")
	}
	if idx < 0 {
		return nil
	}
	return &sessions[idx]
}

// sessionSearch is the plain text the fallback menu matches on: title and
// directory, without color codes or the relative-age suffix.
func sessionSearch(s Session) string {
	return s.Title + " " + s.CWD
}

// findSession returns the session with the given ID, or nil when it does not
// exist under projectsDir.
func findSession(projectsDir, id string) *Session {
	if id == "" || strings.ContainsRune(id, filepath.Separator) {
		return nil
	}
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil
	}
	name := id + ".jsonl"
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if s, ok := readSession(filepath.Join(projectsDir, e.Name(), name), name); ok {
			return &s
		}
	}
	return nil
}

func sessionLabel(s Session, home string) string {
	proj := s.CWD
	if s.CWD == home || (home != "" && strings.HasPrefix(s.CWD, home+string(filepath.Separator))) {
		proj = "~" + strings.TrimPrefix(s.CWD, home)
	}
	return fmt.Sprintf("%s  %s  %s", dim(fmt.Sprintf("%-10s", relTime(s.Mod))), s.Title, dim(proj))
}

// listSessions scans every *.jsonl under projects, newest first. A non-empty
// scope keeps only sessions whose working directory equals it.
func listSessions(projectsDir, scope string) ([]Session, error) {
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s (no Claude Code sessions?)", projectsDir)
	}

	var sessions []Session
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(projectsDir, e.Name()))
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			if s, ok := readSession(filepath.Join(projectsDir, e.Name(), f.Name()), f.Name()); ok {
				sessions = append(sessions, s)
			}
		}
	}

	if scope != "" {
		kept := sessions[:0]
		for _, s := range sessions {
			if s.CWD == scope {
				kept = append(kept, s)
			}
		}
		sessions = kept
	}

	sort.Slice(sessions, func(i, j int) bool { return sessions[i].Mod.After(sessions[j].Mod) })
	return sessions, nil
}

// headLimit bounds how much of a session file is read to derive title/cwd.
const headLimit = 64 * 1024

// readSession derives a Session from one JSONL file: the title prefers a
// claude-written summary line, otherwise the first real user message; the
// working directory comes from the recorded cwd field.
func readSession(path, name string) (Session, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return Session{}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return Session{}, false
	}
	defer f.Close()

	head := make([]byte, headLimit)
	n, _ := io.ReadFull(f, head)

	s := Session{
		ID:  strings.TrimSuffix(name, ".jsonl"),
		Mod: fi.ModTime(),
	}
	var summary, firstUser string
	for line := range strings.SplitSeq(string(head[:n]), "\n") {
		var e struct {
			Type    string `json:"type"`
			Summary string `json:"summary"`
			CWD     string `json:"cwd"`
			Message *struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		if e.CWD != "" && s.CWD == "" {
			s.CWD = e.CWD
		}
		if e.Type == "summary" && e.Summary != "" && summary == "" {
			summary = e.Summary
		} else if e.Type == "user" && e.Message != nil && firstUser == "" {
			firstUser = userText(e.Message.Content)
		}
	}

	s.Title = summary
	if s.Title == "" {
		s.Title = firstUser
	}
	if s.Title == "" {
		s.Title = "(no title)"
	}
	return s, true
}

// userText extracts displayable text from a user message content, which is
// either a plain string or an array of content blocks. Boilerplate entries
// claude writes into user turns yield "".
func userText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return cleanUserText(s)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) == nil {
		for _, b := range blocks {
			if b.Type == "text" {
				if t := cleanUserText(b.Text); t != "" {
					return t
				}
			}
		}
	}
	return ""
}

func cleanUserText(s string) string {
	for _, prefix := range []string{"<local-command-", "Caveat:", "<command-name>", "<command-message>", "<command-args>", "<bash"} {
		if strings.HasPrefix(s, prefix) {
			return ""
		}
	}
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	r := []rune(s)
	if len(r) > 80 {
		r = append(r[:80], []rune("…")...)
	}
	return string(r)
}

// claudeConfigDir returns the Claude Code config directory, honoring
// CLAUDE_CONFIG_DIR.
func claudeConfigDir(home string) string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	return filepath.Join(home, ".claude")
}
