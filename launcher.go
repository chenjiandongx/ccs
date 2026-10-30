package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// launch spawns claude with the provider's effective settings passed inline
// via --settings (claude accepts a JSON string) and the provider's model
// pinned via --model. A non-empty resumeID resumes that session in its
// original working directory (dir). Signals received by ccs are forwarded to
// the child instead of killing it, so terminal Ctrl-C keeps working while ccs
// waits for claude to exit. Returns claude's exit code.
func launch(provider string, settings map[string]any, resumeID, dir string) (int, error) {
	// Resolve the model and write it back into the settings env, so values
	// leaked from ~/.claude/settings.json (written by the cc-switch desktop
	// app for whichever provider is current there) cannot bleed through keys
	// this provider does not define.
	model := modelOf(settings)
	if model != "" {
		env, _ := settings["env"].(map[string]any)
		if env == nil {
			env = map[string]any{}
			settings["env"] = env
		}
		env["ANTHROPIC_MODEL"] = model
		if _, ok := env["ANTHROPIC_REASONING_MODEL"]; !ok {
			env["ANTHROPIC_REASONING_MODEL"] = model
		}
	} else {
		fmt.Fprintln(os.Stderr, yellow("[!] Provider defines no model; claude will pick its own default"))
	}

	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return 0, fmt.Errorf("encoding settings: %w", err)
	}

	args := []string{"--settings", string(settingsJSON)}
	if model != "" {
		args = append(args, "--model", model)
	}
	if resumeID != "" {
		args = append(args, "--resume", resumeID)
	}

	if _, err := exec.LookPath("claude"); err != nil {
		return 0, fmt.Errorf("claude CLI not found in PATH (install Claude Code first)")
	}

	fmt.Printf("→ Launching [%s]\n", provider)

	cmd := exec.Command("claude", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = dir

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		for sig := range sigCh {
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
		}
	}()

	if err := cmd.Run(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			return 0, fmt.Errorf("launching claude: %w", err)
		}
		if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal()), nil
		}
		return exitErr.ExitCode(), nil
	}
	return 0, nil
}
