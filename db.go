package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

// Provider is one Claude provider entry from the CC-Switch database.
type Provider struct {
	Name                string
	Config              map[string]any
	CommonConfigEnabled bool
	IsCurrent           bool
}

// loadDB reads all Claude providers and the shared common config from the
// CC-Switch SQLite database. The database is opened read-only.
func loadDB(path string) ([]Provider, map[string]any, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, nil, fmt.Errorf(
			"CC-Switch database not found: %s\nPlease install CC-Switch and configure at least one provider first.", path)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT name, settings_config, meta, is_current
		FROM providers
		WHERE app_type = 'claude'
		ORDER BY is_current DESC, sort_index ASC, name ASC`)
	if err != nil {
		return nil, nil, fmt.Errorf("reading providers: %w", err)
	}
	defer rows.Close()

	var providers []Provider
	for rows.Next() {
		var name, settingsConfig, meta string
		var isCurrent bool
		if err := rows.Scan(&name, &settingsConfig, &meta, &isCurrent); err != nil {
			return nil, nil, fmt.Errorf("reading providers: %w", err)
		}

		var cfg map[string]any
		if err := json.Unmarshal([]byte(settingsConfig), &cfg); err != nil {
			cfg = map[string]any{}
		}
		var m struct {
			CommonConfigEnabled bool `json:"commonConfigEnabled"`
		}
		_ = json.Unmarshal([]byte(meta), &m)

		providers = append(providers, Provider{
			Name:                name,
			Config:              cfg,
			CommonConfigEnabled: m.CommonConfigEnabled,
			IsCurrent:           isCurrent,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("reading providers: %w", err)
	}
	if len(providers) == 0 {
		return nil, nil, fmt.Errorf("no Claude providers found in CC-Switch database")
	}

	common := map[string]any{}
	var value string
	if err := db.QueryRow(
		`SELECT value FROM settings WHERE key = 'common_config_claude'`).Scan(&value); err == nil {
		_ = json.Unmarshal([]byte(value), &common)
	}
	return providers, common, nil
}
