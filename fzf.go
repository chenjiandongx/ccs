package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// pickWithFzf presents labels through fzf and returns the chosen index.
// handled is false when fzf is unavailable or failed, in which case the
// caller should fall back to the numbered menu; a negative index with handled
// true means the user canceled.
func pickWithFzf(labels []string, prompt string) (idx int, handled bool) {
	if len(labels) == 0 {
		return -1, false
	}
	path, err := exec.LookPath("fzf")
	if err != nil {
		return -1, false
	}

	var in bytes.Buffer
	for i, label := range labels {
		fmt.Fprintf(&in, "%d\t%s\n", i, oneLine(label))
	}

	cmd := exec.Command(path,
		"--ansi",
		"--reverse",
		"--height=60%",
		"--delimiter=\t",
		"--with-nth=2",
		"--tiebreak=index",
		"--prompt="+prompt,
	)
	cmd.Stdin = &in
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			if code := ee.ExitCode(); code == 1 || code == 130 {
				return -1, true // no match or canceled
			}
		}
		return -1, false
	}

	line := strings.TrimSuffix(string(out), "\n")
	field, _, _ := strings.Cut(line, "\t")
	n, convErr := strconv.Atoi(field)
	if convErr != nil || n < 0 || n >= len(labels) {
		return -1, false
	}
	return n, true
}

// oneLine flattens tabs and newlines so a field cannot break fzf's
// tab-delimited line format.
func oneLine(s string) string {
	return strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(s)
}
