package main

import (
	"strings"
	"testing"
)

func testPullID(t *testing.T, rawURL string) pullID {
	t.Helper()
	id, err := parsePullURL(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestReviewSearchIncludesTeamsWithoutDependabotScope(t *testing.T) {
	queries := searches(searchOptions{dependabotRepos: []string{"acme/dependencies"}})
	for i, qualifier := range []string{"user-review-requested:@me", "team-review-requested-user:@me"} {
		args := strings.Join(queries[i].args, " ")
		if !strings.Contains(args, qualifier) || strings.Contains(args, "--repo=") {
			t.Fatalf("unexpected review search: %s", args)
		}
	}
	for i, qualifier := range []string{"--assignee=@me", "user-review-requested:@me"} {
		query := queries[3+i]
		args := strings.Join(query.args, " ")
		if query.tab != _dependabotTab || !strings.Contains(args, "--repo=acme/dependencies") ||
			!strings.Contains(args, "--app=dependabot") || !strings.Contains(args, qualifier) {
			t.Fatalf("unexpected Dependabot search: %s", args)
		}
	}
	queries = searches(searchOptions{
		dependabotRepos: []string{"acme/dependencies"},
		scope:           []string{"acme/api"},
	})
	for _, query := range queries[:3] {
		if args := strings.Join(query.args, " "); !strings.Contains(args, "--repo=acme/api") {
			t.Fatalf("missing PR scope: %s", args)
		}
	}
}
