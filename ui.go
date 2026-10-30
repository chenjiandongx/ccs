package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var noColor = os.Getenv("NO_COLOR") != ""

func colorize(code, s string) string {
	if noColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func red(s string) string    { return colorize("31", s) }
func green(s string) string  { return colorize("32", s) }
func yellow(s string) string { return colorize("33", s) }
func dim(s string) string    { return colorize("2", s) }
func bold(s string) string   { return colorize("1", s) }

var stdin = bufio.NewReader(os.Stdin)

func readLine() (string, error) {
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// maxShow caps how many menu entries are printed per screen.
const maxShow = 30

// pickInteractive prints labels as a numbered menu. A numeric input selects
// an entry; any other input refilters the menu by case-insensitive substring
// and reprints; "q", empty input, or EOF cancels. Returns the index into
// labels or -1.
func pickInteractive(labels []string, prompt string) int {
	return pickInteractiveSearch(labels, labels, prompt)
}

// pickInteractiveSearch is pickInteractive with a separate text to match on,
// so displayed labels may carry color while filtering stays plain.
func pickInteractiveSearch(labels, searches []string, prompt string) int {
	all := make([]int, len(labels))
	for i := range all {
		all[i] = i
	}
	idx := all
	for {
		shown := idx
		if len(shown) > maxShow {
			shown = shown[:maxShow]
		}
		if len(shown) == 0 {
			fmt.Println(dim("  (no matches)"))
		}
		for n, i := range shown {
			fmt.Printf("  %s  %s\n", dim(fmt.Sprintf("%2d", n+1)), labels[i])
		}
		fmt.Println()
		fmt.Printf("%s: ", prompt)
		line, err := readLine()
		if err != nil || line == "" || strings.EqualFold(line, "q") {
			return -1
		}
		if n, e := strconv.Atoi(strings.TrimSpace(line)); e == nil && n >= 1 && n <= len(shown) {
			return shown[n-1]
		}
		idx = filterIndices(searches, all, line)
	}
}

// filterIndices returns the indices of labels containing query
// (case-insensitive substring).
func filterIndices(labels []string, candidates []int, query string) []int {
	q := strings.ToLower(query)
	var out []int
	for _, i := range candidates {
		if strings.Contains(strings.ToLower(labels[i]), q) {
			out = append(out, i)
		}
	}
	return out
}

// pickProviderNamed resolves a user-typed provider name, printing notices
// for ambiguous or missing matches. Returns nil when nothing matches.
func pickProviderNamed(providers []Provider, query string) *Provider {
	q := strings.ToLower(query)
	var matches []*Provider
	for i := range providers {
		if strings.Contains(strings.ToLower(providers[i].Name), q) {
			matches = append(matches, &providers[i])
		}
	}
	if len(matches) == 0 {
		fmt.Fprintln(os.Stderr, red(`No provider matching "`+query+`".`))
		names := make([]string, len(providers))
		for i, p := range providers {
			names[i] = p.Name
		}
		fmt.Fprintln(os.Stderr, dim("Available: "+strings.Join(names, " / ")))
		return nil
	}
	selected := matches[0]
	for _, m := range matches {
		if m.IsCurrent {
			selected = m
		}
	}
	if len(matches) > 1 {
		names := make([]string, len(matches))
		for i, m := range matches {
			names[i] = m.Name
		}
		fmt.Println(yellow("Multiple matches: " + strings.Join(names, ", ")))
		suffix := ""
		if selected.IsCurrent {
			suffix = " (current)"
		}
		fmt.Println(dim("Using: " + selected.Name + suffix))
	}
	return selected
}

func interactiveProviderSelect(providers []Provider) *Provider {
	labels := make([]string, len(providers))
	for i, p := range providers {
		label := p.Name
		if p.IsCurrent {
			label += " " + green("(current)")
		}
		if m := modelOf(p.Config); m != "" {
			label += dim("  (" + m + ")")
		}
		labels[i] = label
	}
	idx := pickInteractive(labels, "Select a provider (number or filter, q to cancel)")
	if idx < 0 {
		return nil
	}
	return &providers[idx]
}

func printProviderList(providers []Provider) {
	fmt.Println(bold("Configured Claude providers:"))
	fmt.Println()
	for i, p := range providers {
		marker := ""
		if p.IsCurrent {
			marker = " " + green("● current")
		}
		model := ""
		if m := modelOf(p.Config); m != "" {
			model = dim("  (" + m + ")")
		}
		fmt.Printf("  %s  %s%s%s\n", dim(fmt.Sprintf("%2d", i+1)), p.Name, marker, model)
	}
}

// relTime renders a coarse "3h ago"-style age.
func relTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}
