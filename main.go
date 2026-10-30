// Command ccs launches Claude Code with providers configured in CC-Switch.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const version = "0.2.0"

type options struct {
	showVersion bool
	showHelp    bool
	showList    bool
	session     bool
	sessionID   string
	provider    string
}

// normalizeSessionArgs rewrites the optional-value -s/--session flag into
// name=value form so the flag package parses it: a bare flag becomes name=
// (picker mode) and a following non-flag argument is attached as name=value.
func normalizeSessionArgs(argv []string) []string {
	out := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a != "-s" && a != "--session" {
			out = append(out, a)
			continue
		}
		if i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "-") {
			out = append(out, a+"="+argv[i+1])
			i++
			continue
		}
		out = append(out, a+"=")
	}
	return out
}

// parseArgs parses ccs's flags with the standard flag package. Unknown flags
// and bare arguments are errors.
func parseArgs(argv []string) options {
	fs := flag.NewFlagSet("ccs", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var o options
	fs.StringVar(&o.provider, "p", "", "provider to launch with")
	fs.StringVar(&o.provider, "provider", "", "provider to launch with")
	fs.StringVar(&o.sessionID, "s", "", "session ID to resume (picker when empty)")
	fs.StringVar(&o.sessionID, "session", "", "session ID to resume (picker when empty)")
	fs.BoolVar(&o.showList, "l", false, "list providers without launching")
	fs.BoolVar(&o.showList, "list", false, "list providers without launching")
	fs.BoolVar(&o.showVersion, "v", false, "print version and exit")
	fs.BoolVar(&o.showVersion, "version", false, "print version and exit")

	err := fs.Parse(normalizeSessionArgs(argv))
	switch {
	case err == nil:
	case errors.Is(err, flag.ErrHelp):
		o.showHelp = true
		return o
	default:
		die("unknown flag " + extractFlagError(err) + " (see ccs --help)")
	}
	if rest := fs.Args(); len(rest) > 0 {
		die("unexpected argument: " + rest[0] + " (see ccs --help)")
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "s" || f.Name == "session" {
			o.session = true
		}
	})
	return o
}

// extractFlagError recovers the offending flag from flag's error text.
func extractFlagError(err error) string {
	if _, rest, ok := strings.Cut(err.Error(), ":"); ok {
		return strings.TrimSpace(rest)
	}
	return err.Error()
}

func main() {
	o := parseArgs(os.Args[1:])
	if o.showVersion {
		fmt.Println("ccs " + version)
		return
	}
	if o.showHelp {
		printHelp()
		return
	}

	home, err := os.UserHomeDir()
	if err != nil {
		die("cannot determine home directory: " + err.Error())
	}
	providers, common, err := loadDB(filepath.Join(home, ".cc-switch", "cc-switch.db"))
	if err != nil {
		die(err.Error())
	}

	if o.showList {
		printProviderList(providers)
		return
	}

	var selected *Provider
	if o.provider != "" {
		selected = pickProviderNamed(providers, o.provider)
		if selected == nil {
			os.Exit(1)
		}
	} else if !o.session {
		selected = interactiveProviderSelect(providers)
		if selected == nil {
			return
		}
	}

	resumeID := ""
	dir := ""
	if o.session {
		if selected == nil {
			selected = currentProvider(providers)
		}
		fmt.Println(dim("provider: " + selected.Name))
		claudeDir := claudeConfigDir(home)
		var s *Session
		if o.sessionID != "" {
			projectsDir := filepath.Join(claudeDir, "projects")
			s = findSession(projectsDir, o.sessionID)
			if s == nil {
				die("no session " + o.sessionID + " under " + projectsDir)
			}
		} else {
			scope := ""
			if cwd, err := os.Getwd(); err == nil {
				scope = cwd
			}
			s = chooseSession(claudeDir, home, scope)
			if s == nil {
				return
			}
		}
		resumeID = s.ID
		dir = s.CWD
	}

	settings := buildSettings(*selected, common)
	code, err := launch(selected.Name, settings, resumeID, dir)
	if err != nil {
		die(err.Error())
	}
	os.Exit(code)
}

func currentProvider(providers []Provider) *Provider {
	for i := range providers {
		if providers[i].IsCurrent {
			return &providers[i]
		}
	}
	return &providers[0]
}

func printHelp() {
	fmt.Printf(`
%s — launch Claude Code with CC-Switch providers

USAGE
  ccs                Pick a provider from a menu
  ccs -p <name>      Launch with a fuzzy-matched provider
  ccs -s             Pick a session in this directory to resume
  ccs -s <id>        Resume that session directly
  ccs -s -p <name>   Resume with that provider
  ccs -l             List providers

OPTIONS
  -p, --provider <name>   Provider to launch with
  -s, --session [id]      Resume a session: picker here, or the given ID
  -l, --list              List providers without launching
  -v, --version           Print version and exit
  -h, --help              Show this help

The model comes from the provider's ANTHROPIC_MODEL automatically.
`, bold("ccs"))
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, red(msg))
	os.Exit(1)
}
