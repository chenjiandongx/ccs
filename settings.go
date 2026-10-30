package main

// buildSettings returns the effective Claude settings for a provider: the
// provider's settings_config deep-merged with the CC-Switch common config
// when enabled. The common config wins on leaf conflicts, mirroring
// cc-switch's json_deep_merge. Inputs are not mutated.
func buildSettings(p Provider, common map[string]any) map[string]any {
	if !p.CommonConfigEnabled || len(common) == 0 {
		return p.Config
	}
	merged, _ := deepCopy(p.Config).(map[string]any)
	if merged == nil {
		merged = map[string]any{}
	}
	deepMerge(merged, common)
	return merged
}

// deepMerge merges source into target; object↔object recurses, any other
// combination overwrites the target value.
func deepMerge(target, source map[string]any) {
	for k, sv := range source {
		if tv, ok := target[k].(map[string]any); ok {
			if sm, ok := sv.(map[string]any); ok {
				deepMerge(tv, sm)
				continue
			}
		}
		target[k] = deepCopy(sv)
	}
}

func deepCopy(v any) any {
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, vv := range t {
			m[k] = deepCopy(vv)
		}
		return m
	case []any:
		s := make([]any, len(t))
		for i, vv := range t {
			s[i] = deepCopy(vv)
		}
		return s
	default:
		return t
	}
}

// modelOf returns the launch model: env.ANTHROPIC_MODEL, falling back to the
// provider's default-tier mappings (sonnet, then opus, then haiku), or "".
func modelOf(settings map[string]any) string {
	env, _ := settings["env"].(map[string]any)
	for _, key := range []string{
		"ANTHROPIC_MODEL",
		"ANTHROPIC_DEFAULT_SONNET_MODEL",
		"ANTHROPIC_DEFAULT_OPUS_MODEL",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL",
	} {
		if m, _ := env[key].(string); m != "" {
			return m
		}
	}
	return ""
}
