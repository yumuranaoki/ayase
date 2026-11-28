package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const _githubHost = "github.com"

var _qualifiedName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type pullID struct {
	host       string
	repository string
	number     int
}

func (id pullID) url() string {
	return fmt.Sprintf("https://%s/%s/pull/%d", id.host, id.repository, id.number)
}

func parsePullURL(raw string) (pullID, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != _githubHost || u.User != nil {
		return pullID{}, errors.New("invalid GitHub PR URL")
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(parts) != 4 || parts[2] != "pull" {
		return pullID{}, errors.New("invalid GitHub PR path")
	}
	repo := strings.Join(parts[:2], "/")
	number, err := strconv.Atoi(parts[3])
	if err != nil || number <= 0 || !validName(repo) {
		return pullID{}, errors.New("invalid GitHub PR identifier")
	}
	return pullID{host: _githubHost, repository: strings.ToLower(repo), number: number}, nil
}

func validName(value string) bool {
	if !_qualifiedName.MatchString(value) {
		return false
	}
	for _, part := range strings.Split(value, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

type pull struct {
	id            pullID
	title, author string
	draft         bool
	updated       time.Time
	comments      int
}

func isDependabot(login string) bool {
	return strings.EqualFold(login, "dependabot[bot]")
}

type detail struct {
	Title          string `json:"title"`
	Body           string `json:"body"`
	State          string `json:"state"`
	ReviewDecision string `json:"reviewDecision"`
	HeadRefOID     string `json:"headRefOid"`
	Author         struct {
		Login string `json:"login"`
	} `json:"author"`
	StatusCheckRollup []struct {
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		State      string `json:"state"`
	} `json:"statusCheckRollup"`
}

func (d detail) checks() string {
	if len(d.StatusCheckRollup) == 0 {
		return "No checks"
	}
	pending, unknown := false, false
	for _, check := range d.StatusCheckRollup {
		switch check.Conclusion {
		case "FAILURE", "TIMED_OUT", "CANCELLED", "ACTION_REQUIRED", "STARTUP_FAILURE", "STALE":
			return "Failing"
		case "SUCCESS", "NEUTRAL", "SKIPPED":
			continue
		}
		switch check.State {
		case "ERROR", "FAILURE":
			return "Failing"
		case "SUCCESS":
			continue
		case "PENDING", "EXPECTED":
			pending = true
		default:
			if check.Status != "" && check.Status != "COMPLETED" {
				pending = true
			} else {
				unknown = true
			}
		}
	}
	if pending {
		return "Pending"
	}
	if unknown {
		return "Unknown"
	}
	return "Passing"
}

type search struct {
	tab    int
	reason string
	args   []string
}

type searchOptions struct {
	dependabotRepos   []string
	scope             []string
	teams             []string
	excludedRepos     []string
	includeDependabot bool
}

func searches(opts searchOptions) []search {
	result := []search{
		{tab: _reviewTab, reason: "you", args: []string{"user-review-requested:@me", "--draft=false"}},
		{tab: _reviewTab, reason: "your teams", args: []string{"team-review-requested-user:@me", "--draft=false"}},
	}
	for _, team := range opts.teams {
		result = append(result, search{
			tab:    _reviewTab,
			reason: team,
			args:   []string{"team-review-requested:" + team, "--draft=false"},
		})
	}
	result = append(result,
		search{tab: _mineTab, reason: "Open", args: []string{"--author=@me"}},
		search{tab: _dependabotTab, reason: "Assigned to you", args: []string{"--app=dependabot", "--assignee=@me"}},
		search{tab: _dependabotTab, reason: "Review requested from you", args: []string{"--app=dependabot", "user-review-requested:@me"}},
	)
	dependabotRepos := opts.dependabotRepos
	if len(dependabotRepos) == 0 {
		dependabotRepos = opts.scope
	}
	for i := range result {
		if result[i].tab == _reviewTab && !opts.includeDependabot {
			result[i].args = append(result[i].args, "-author:app/dependabot")
		}
		repositories := opts.scope
		if result[i].tab == _dependabotTab {
			repositories = dependabotRepos
		}
		for _, repo := range repositories {
			result[i].args = append(result[i].args, "--repo="+repo)
		}
		for _, repo := range opts.excludedRepos {
			result[i].args = append(result[i].args, "-repo:"+strings.ToLower(repo))
		}
	}
	return result
}

func ghJSON(ctx context.Context, result any, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Env = append(cmd.Environ(),
		"GH_HOST="+_githubHost,
		"GH_PROMPT_DISABLED=1",
		"GH_NO_UPDATE_NOTIFIER=1",
		"GH_NO_EXTENSION_UPDATE_NOTIFIER=1",
	)
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var failure *exec.ExitError
	if errors.As(err, &failure) && len(failure.Stderr) > 0 {
		message := strings.TrimSpace(clean(string(failure.Stderr)))
		return errors.New(strings.ReplaceAll(message, "\n", " "))
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(output, result); err != nil {
		return fmt.Errorf("invalid gh JSON: %w", err)
	}
	return nil
}

func fetchSearch(ctx context.Context, query search, limit int) ([]pull, error) {
	var items []struct {
		URL     string `json:"url"`
		Title   string `json:"title"`
		IsDraft bool   `json:"isDraft"`
		Author  struct {
			Login string `json:"login"`
		} `json:"author"`
		UpdatedAt     time.Time `json:"updatedAt"`
		CommentsCount int       `json:"commentsCount"`
	}
	args := []string{"search", "prs", "--state=open", "--sort=updated", "--order=desc",
		"--limit=" + strconv.Itoa(limit), "--json=url,title,isDraft,author,updatedAt,commentsCount"}
	for _, arg := range query.args {
		if strings.HasPrefix(arg, "--") {
			args = append(args, arg)
		}
	}
	args = append(args, "--")
	for _, arg := range query.args {
		if !strings.HasPrefix(arg, "--") {
			args = append(args, arg)
		}
	}
	if err := ghJSON(ctx, &items, args...); err != nil {
		return nil, err
	}
	excluded := make(map[string]bool)
	for _, arg := range query.args {
		if repo, found := strings.CutPrefix(arg, "-repo:"); found {
			excluded[repo] = true
		}
	}
	rows := make([]pull, 0, len(items))
	for _, item := range items {
		id, err := parsePullURL(item.URL)
		if err != nil {
			return nil, err
		}
		if excluded[id.repository] {
			continue
		}
		rows = append(rows, pull{
			id:       id,
			title:    item.Title,
			author:   item.Author.Login,
			draft:    item.IsDraft,
			updated:  item.UpdatedAt,
			comments: item.CommentsCount,
		})
	}
	return rows, nil
}

type pullComment struct {
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
}

func fetchComments(ctx context.Context, id pullID) ([]pullComment, error) {
	var pages [][]pullComment
	endpoint := fmt.Sprintf("repos/%s/issues/%d/comments?per_page=100", id.repository, id.number)
	if err := ghJSON(ctx, &pages, "api", "--paginate", "--slurp", endpoint); err != nil {
		return nil, err
	}
	var comments []pullComment
	for _, page := range pages {
		comments = append(comments, page...)
	}
	return comments, nil
}

func fetchDetail(ctx context.Context, id pullID) (detail, error) {
	var result detail
	err := ghJSON(ctx, &result, "pr", "view", id.url(), "--json=title,body,state,author,reviewDecision,headRefOid,statusCheckRollup")
	return result, err
}
