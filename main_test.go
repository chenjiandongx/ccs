package main

import "testing"

func TestParseSessionFlag(t *testing.T) {
	tests := []struct {
		name      string
		argv      []string
		session   bool
		sessionID string
		provider  string
	}{
		{"picker short", []string{"-s"}, true, "", ""},
		{"picker long", []string{"--session"}, true, "", ""},
		{"id after short", []string{"-s", "70a15e9a"}, true, "70a15e9a", ""},
		{"id after long", []string{"--session", "70a15e9a"}, true, "70a15e9a", ""},
		{"id equals short", []string{"-s=70a15e9a"}, true, "70a15e9a", ""},
		{"id equals long", []string{"--session=70a15e9a"}, true, "70a15e9a", ""},
		{"id before provider", []string{"-s", "70a15e9a", "-p", "foo"}, true, "70a15e9a", "foo"},
		{"picker before provider", []string{"-s", "-p", "foo"}, true, "", "foo"},
		{"no session flag", []string{"-p", "foo"}, false, "", "foo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := parseArgs(tt.argv)
			if o.session != tt.session || o.sessionID != tt.sessionID || o.provider != tt.provider {
				t.Fatalf("got session=%v id=%q provider=%q", o.session, o.sessionID, o.provider)
			}
		})
	}
}
