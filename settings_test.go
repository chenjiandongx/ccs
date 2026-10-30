package main

import (
	"reflect"
	"testing"
)

func TestDeepMerge(t *testing.T) {
	tests := []struct {
		name   string
		target map[string]any
		source map[string]any
		want   map[string]any
	}{
		{
			name:   "common wins leaf conflicts, recurses objects",
			target: map[string]any{"env": map[string]any{"A": "keep", "B": "old"}, "x": 1},
			source: map[string]any{"env": map[string]any{"B": "new", "C": "add"}, "y": true},
			want:   map[string]any{"env": map[string]any{"A": "keep", "B": "new", "C": "add"}, "x": 1, "y": true},
		},
		{
			name:   "type mismatch overwrites with source",
			target: map[string]any{"a": map[string]any{"k": "v"}},
			source: map[string]any{"a": "scalar"},
			want:   map[string]any{"a": "scalar"},
		},
		{
			name:   "arrays replaced wholesale",
			target: map[string]any{"plugins": []any{"a", "b"}},
			source: map[string]any{"plugins": []any{"c"}},
			want:   map[string]any{"plugins": []any{"c"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deepMerge(tt.target, tt.source)
			if !reflect.DeepEqual(tt.target, tt.want) {
				t.Fatalf("merge result = %#v, want %#v", tt.target, tt.want)
			}
		})
	}
}

func TestBuildSettings(t *testing.T) {
	provider := Provider{
		Name:   "p",
		Config: map[string]any{"env": map[string]any{"ANTHROPIC_MODEL": "m1"}},
	}
	common := map[string]any{"statusLine": map[string]any{"cmd": "x"}}

	t.Run("disabled common returns provider config as-is", func(t *testing.T) {
		got := buildSettings(provider, common)
		if !reflect.DeepEqual(got, provider.Config) {
			t.Fatalf("got %#v", got)
		}
	})

	t.Run("nil provider config with common enabled yields common only", func(t *testing.T) {
		on := provider
		on.CommonConfigEnabled = true
		on.Config = nil

		got := buildSettings(on, common)
		if !reflect.DeepEqual(got, common) {
			t.Fatalf("got %#v", got)
		}
	})

	t.Run("enabled common is merged without mutating inputs", func(t *testing.T) {
		on := provider
		on.CommonConfigEnabled = true
		cfgCopy := map[string]any{"env": map[string]any{"ANTHROPIC_MODEL": "m1"}}
		commonCopy := map[string]any{"statusLine": map[string]any{"cmd": "x"}}

		got := buildSettings(on, commonCopy)

		want := map[string]any{
			"env":        map[string]any{"ANTHROPIC_MODEL": "m1"},
			"statusLine": map[string]any{"cmd": "x"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
		if !reflect.DeepEqual(on.Config, cfgCopy) {
			t.Fatalf("provider config mutated: %#v", on.Config)
		}
		if !reflect.DeepEqual(commonCopy, common) {
			t.Fatalf("common config mutated: %#v", commonCopy)
		}
	})
}

func TestModelOf(t *testing.T) {
	if m := modelOf(map[string]any{"env": map[string]any{"ANTHROPIC_MODEL": "glm-4.7"}}); m != "glm-4.7" {
		t.Fatalf("explicit: got %q", m)
	}
	if m := modelOf(map[string]any{"env": map[string]any{"ANTHROPIC_DEFAULT_SONNET_MODEL": "glm-5.3"}}); m != "glm-5.3" {
		t.Fatalf("sonnet fallback: got %q", m)
	}
	if m := modelOf(map[string]any{"env": map[string]any{
		"ANTHROPIC_DEFAULT_OPUS_MODEL":  "opus-id",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL": "haiku-id",
	}}); m != "opus-id" {
		t.Fatalf("opus preferred over haiku: got %q", m)
	}
	if m := modelOf(map[string]any{"env": map[string]any{"ANTHROPIC_DEFAULT_HAIKU_MODEL": "haiku-id"}}); m != "haiku-id" {
		t.Fatalf("haiku fallback: got %q", m)
	}
	if m := modelOf(map[string]any{"env": map[string]any{}}); m != "" {
		t.Fatalf("empty: got %q", m)
	}
	if m := modelOf(map[string]any{}); m != "" {
		t.Fatalf("no env: got %q", m)
	}
}
