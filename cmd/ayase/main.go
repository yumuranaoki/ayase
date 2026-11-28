package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
)

type names []string

func (n *names) String() string { return strings.Join(*n, ", ") }

func (n *names) Set(value string) error {
	if !validName(value) {
		return fmt.Errorf("expected owner/name, got %q", value)
	}
	for _, existing := range *n {
		if strings.EqualFold(existing, value) {
			return nil
		}
	}
	*n = append(*n, value)
	return nil
}

func run() error {
	flag.Usage = func() {
		// Usage output is best effort because flag.Usage cannot return an error.
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "Usage: ayase [options]")
		flag.PrintDefaults()
	}
	var repos, scope, teams, excludedRepos names
	flag.Var(&repos, "repo", "Watch Dependabot in owner/repo (repeatable)")
	flag.Var(&scope, "scope", "Limit Need to review and Mine to owner/repo (repeatable)")
	flag.Var(&excludedRepos, "exclude-repo", "Exclude owner/repo from all tabs (repeatable)")
	flag.Var(&teams, "team", "Include requests for an org/team-slug (repeatable)")
	includeDependabot := flag.Bool("include-dependabot", false, "Include Dependabot in Need to review")
	limit := flag.Int("limit", 100, "Results per search")
	interval := flag.Duration("interval", time.Hour, "Automatic refresh interval")
	flag.Parse()
	if flag.NArg() != 0 || *limit < 1 || *limit > 1000 || *interval <= 0 {
		return errors.New("use -help for options (limit must be 1–1000 and interval must be positive)")
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.EnableMouse(tcell.MouseButtonEvents)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	queries := searches(searchOptions{
		dependabotRepos:   repos,
		scope:             scope,
		teams:             teams,
		excludedRepos:     excludedRepos,
		includeDependabot: *includeDependabot,
	})
	runInbox(ctx, screen, queries, inboxOptions{
		limit:             *limit,
		excludeDependabot: !*includeDependabot,
	}, *interval)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ayase:", err)
		os.Exit(1)
	}
}
