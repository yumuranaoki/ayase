package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func applySearchResults(a *inbox, results []searchResult) {
	for i, result := range results {
		a.applySearch(i, result)
	}
}

func TestRefreshRetainsFailedSearchAndSelectedPull(t *testing.T) {
	queries := searches(searchOptions{teams: []string{"acme/frontend"}})
	a := newInbox(context.Background(), nil, queries, inboxOptions{limit: 100})
	first := testPullID(t, "https://github.com/Acme/web/pull/1")
	second := testPullID(t, "https://github.com/acme/web/pull/2")
	now := time.Now()
	applySearchResults(a, []searchResult{
		{pulls: []pull{{id: first, updated: now}, {id: second, updated: now.Add(-time.Minute)}}, at: now},
		{pulls: []pull{{id: second, updated: now}}, at: now},
		{at: now},
		{at: now},
	})
	if len(a.tabs[_reviewTab].rows) != 2 || len(a.tabs[_reviewTab].rows[1].reasons) != 2 {
		t.Fatalf("review requests were not merged: %+v", a.tabs[_reviewTab].rows)
	}
	a.tabs[_reviewTab].selected = 1
	applySearchResults(a, []searchResult{
		{pulls: []pull{{id: second, updated: now.Add(time.Minute)}}, at: now.Add(time.Minute)},
		{err: errors.New("timeout")},
		{at: now},
		{at: now},
	})
	current := a.tabs[_reviewTab]
	if len(current.rows) != 1 || current.rows[current.selected].id != second || len(current.rows[0].reasons) != 2 {
		t.Fatalf("failed search or selection was lost: %+v", current)
	}
	if !strings.Contains(a.status(), "Update incomplete") {
		t.Fatalf("missing update error: %s", a.status())
	}
}

type mouseTrackingScreen struct {
	tcell.SimulationScreen
	mouseEnabled bool
}

func (s *mouseTrackingScreen) EnableMouse(flags ...tcell.MouseFlags) {
	s.SimulationScreen.EnableMouse(flags...)
	s.mouseEnabled = true
}

func (s *mouseTrackingScreen) DisableMouse() {
	s.SimulationScreen.DisableMouse()
	s.mouseEnabled = false
}

func TestNarrowPaneClickOpensPRAndFetchesDetail(t *testing.T) {
	dir := t.TempDir()
	fake := `#!/bin/sh
case "$1 $2" in
  'search prs') printf '%s\n' '[{"url":"https://github.com/acme/api/pull/42","title":"日本語のタイトル","author":{"login":"mika"},"updatedAt":"2026-01-01T00:00:00Z","commentsCount":2}]' ;;
  'api --paginate')
    test "$3" = '--slurp' && test "$4" = 'repos/acme/api/issues/42/comments?per_page=100' || exit 1
    printf '%s\n' '[[{"body":"First comment","created_at":"2026-01-01T00:00:00Z","user":{"login":"taro"}}],[{"body":"Second comment","created_at":"2026-01-01T01:00:00Z","user":{"login":"hanako"}}]]' ;;
  'api graphql')
    printf '%s\n' '{"data":{"p0":{"pullRequest":{"latestOpinionatedReviews":{"nodes":[{"state":"APPROVED","author":{"login":"taro"}},{"state":"DISMISSED","author":{"login":"hanako"}},{"state":"CHANGES_REQUESTED","author":{"login":"mika"}}]}}}}}' ;;
  'pr view')
    test "$3" = "https://github.com/acme/api/pull/42" || exit 1
    printf '%s\n' '{"title":"日本語のタイトルの続きです","body":"**本文のテスト**","state":"OPEN","author":{"login":"mika"},"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}' ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	const fakeGlow = `#!/bin/sh
test "$(cat)" = '**本文のテスト**' || exit 1
printf '\033[38;5;45;48;2;12;34;56;1m本文のテスト\033[0m\n'
`
	if err := os.WriteFile(filepath.Join(dir, "glow"), []byte(fakeGlow), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	screen := &mouseTrackingScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.EnableMouse(tcell.MouseButtonEvents)
	screen.SetSize(24, 20)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	queries := searches(searchOptions{dependabotRepos: []string{"acme/api"}})
	a := newInbox(ctx, screen, queries, inboxOptions{limit: 100})
	defer func() {
		cancel()
		a.workers.Wait()
	}()
	receiveSearch := func() {
		t.Helper()
		select {
		case update := <-a.updates:
			a.receiveSearch(update)
		case <-ctx.Done():
			t.Fatal("search timed out")
		}
	}
	a.refresh(_reviewTab, _automaticRefresh)
	receiveSearch()
	if a.tabs[_reviewTab].pending != 1 || len(a.tabs[_reviewTab].rows) != 1 || a.tabs[_mineTab].pending != 0 {
		t.Fatal("first result should appear while the review tab is still loading and Mine is idle")
	}
	receiveSearch()

	id := a.tabs[_reviewTab].rows[0].id
	approval := fetchApprovals(ctx, []pullID{id})[id]
	if label := approval.label(); label != "Approved: @taro" {
		t.Fatalf("unexpected approvers: %s", label)
	}
	a.approvals[id] = approval
	a.draw()
	width, _ := screen.Size()
	var reviewMeta strings.Builder
	for x := 2; x < width; x++ {
		char, _, _, _ := screen.GetContent(x, a.tabsAt+2)
		reviewMeta.WriteRune(char)
	}
	if got := strings.TrimSpace(reviewMeta.String()); got != "@mika  |  2 unread" {
		t.Fatalf("review metadata = %q, want only author and unread count", got)
	}
	for _, hit := range a.tabHits {
		if hit.index == _mineTab {
			x, y := hit.start%width, 1+hit.start/width
			a.handle(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
			a.handle(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
			break
		}
	}
	if a.active != _mineTab {
		t.Fatalf("clicked tab index = %d, want Mine", a.active)
	}
	if a.tabs[_mineTab].pending != 1 || a.tabs[_dependabotTab].pending != 0 {
		t.Fatal("selecting Mine should load only that tab")
	}
	receiveSearch()
	a.draw()
	when := a.tabs[_mineTab].rows[0].updated.Local().Format("Jan 2 15:04")
	for offset, want := range when {
		char, _, style, _ := screen.GetContent(width-len(when)+offset, a.tabsAt)
		_, background, _ := style.Decompose()
		if char != want || background != _selectedBackground {
			t.Fatalf("expected timestamp %q on the selected PR's first line at offset %d, got %q with background %v", want, offset, char, background)
		}
	}
	char, _, style, _ := screen.GetContent(2, a.tabsAt+1)
	_, _, attrs := style.Decompose()
	if char != '日' || attrs&tcell.AttrBold == 0 {
		t.Fatalf("expected a bold title on the second line, got %q with attributes %v", char, attrs)
	}
	for offset, want := range "@mika  |  2 unread" {
		if char, _, _, _ := screen.GetContent(2+offset, a.tabsAt+2); char != want {
			t.Fatalf("expected unread count on the metadata line, got %q at offset %d", char, offset)
		}
	}
	char, _, style, _ = screen.GetContent(2, a.tabsAt+3)
	foreground, _, _ := style.Decompose()
	if char != 'A' || foreground != tcell.ColorGreen {
		t.Fatalf("expected a green approval label, got %q with foreground %v", char, foreground)
	}
	a.approvals[id] = approvalSummary{}
	a.draw()
	for offset, want := range "Approved: -" {
		char, _, style, _ := screen.GetContent(2+offset, a.tabsAt+3)
		foreground, _, _ := style.Decompose()
		if char != want || foreground != tcell.ColorDefault {
			t.Fatalf("expected %q in the default color at offset %d, got %q with foreground %v", want, offset, char, foreground)
		}
	}
	a.handle(tcell.NewEventMouse(1, a.tabsAt, tcell.Button1, tcell.ModNone))
	if a.view == nil || a.view.row.id.number != 42 {
		t.Fatal("click did not open the PR")
	}
	if screen.mouseEnabled {
		t.Fatal("PR details must release mouse capture for terminal text selection")
	}
	select {
	case result := <-a.details:
		if result.err != nil || result.data.checks() != "Passing" || result.data.Body != "**本文のテスト**" {
			t.Fatalf("unexpected details: %+v", result)
		}
		if clean(result.body) != "本文のテスト" {
			t.Fatalf("expected rendered Markdown from Glow, got %q", result.body)
		}
		a.view.data = &result.data
		a.view.body = result.body
		a.view.loading = false
	case <-ctx.Done():
		t.Fatal("detail timed out")
	}
	a.draw()
	for offset, want := range []rune{'日', 'す'} {
		char, _, style, _ := screen.GetContent(0, a.tabsAt+1+offset)
		_, _, attrs := style.Decompose()
		if char != want || attrs&tcell.AttrBold == 0 {
			t.Fatalf("expected %q in bold on detail title line %d, got %q with attributes %v", want, offset+1, char, attrs)
		}
	}
	cells, _, _ := screen.GetContents()
	var painted strings.Builder
	styledBody := false
	for _, cell := range cells {
		painted.WriteString(string(cell.Runes))
		if string(cell.Runes) == "本" {
			fg, bg, attrs := cell.Style.Decompose()
			styledBody = fg == tcell.PaletteColor(45) && bg == tcell.NewRGBColor(12, 34, 56) && attrs&tcell.AttrBold != 0
		}
	}
	if !styledBody {
		t.Fatal("PR body did not retain its Glow foreground, background, and bold styling")
	}
	if !strings.Contains(strings.ReplaceAll(painted.String(), " ", ""), "本文のテスト") {
		t.Fatalf("PR body missing from screen: %q", painted.String())
	}
	select {
	case result := <-a.commentUpdates:
		if result.err != nil || len(result.comments) != 2 || result.comments[1].Body != "Second comment" {
			t.Fatalf("unexpected paginated comments: %+v", result)
		}
		a.view.comments = result.comments
		a.view.commentsLoading = false
	case <-ctx.Done():
		t.Fatal("comments timed out")
	}
	a.handle(tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModNone))
	if !a.view.showComments || a.readCommentCounts[id] != 2 {
		t.Fatal("opening comments should mark the fetched comments as read")
	}
	a.handle(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	if a.view != nil || a.active != _mineTab || a.tabs[_mineTab].selected != 0 {
		t.Fatal("Delete did not return to the previous selection")
	}
	if !screen.mouseEnabled || a.mouseDown {
		t.Fatal("returning to the list must restore mouse capture and accept the next click")
	}
}

func TestRunInboxStopsInFlightSearchOnQuit(t *testing.T) {
	dir := t.TempDir()
	pidPath := filepath.Join(dir, "gh.pid")
	const fake = `#!/bin/sh
printf '%s\n' "$$" > "$AYASE_TEST_GH_PID"
exec sleep 60
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AYASE_TEST_GH_PID", pidPath)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		runInbox(ctx, screen, searches(searchOptions{}), inboxOptions{limit: 100}, time.Hour)
	}()
	defer func() {
		cancel()
		<-done
	}()

	deadline := time.After(3 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var searchPID int
	for searchPID == 0 {
		select {
		case <-deadline:
			t.Fatal("gh search did not start")
		case <-ticker.C:
			data, err := os.ReadFile(pidPath)
			if errors.Is(err, os.ErrNotExist) || (err == nil && len(data) == 0) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			searchPID, err = strconv.Atoi(strings.TrimSpace(string(data)))
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	screen.InjectKey(tcell.KeyRune, 'q', tcell.ModNone)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("inbox did not exit after q")
	}
	process, err := os.FindProcess(searchPID)
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("gh search process not reaped after quit: %v", err)
	}
}

func TestRepositoryFilterAndDependabotExclusion(t *testing.T) {
	a := newInbox(context.Background(), nil, searches(searchOptions{}), inboxOptions{
		limit:             100,
		excludeDependabot: true,
	})
	human := pull{id: testPullID(t, "https://github.com/acme/api/pull/1"), author: "mika"}
	bot := pull{id: testPullID(t, "https://github.com/acme/api/pull/2"), author: "dependabot[bot]"}
	other := pull{id: testPullID(t, "https://github.com/acme/web/pull/3"), author: "mika"}
	applySearchResults(a, []searchResult{{pulls: []pull{human, bot, other}}, {}, {}, {pulls: []pull{bot}}})
	if len(a.tabs[_reviewTab].rows) != 2 || len(a.tabs[_dependabotTab].rows) != 1 {
		t.Fatal("Dependabot should be excluded only from Need to review")
	}
	a.editFilter()
	for _, char := range "ACME/API" {
		a.handleFilter(tcell.NewEventKey(tcell.KeyRune, char, tcell.ModNone))
	}
	a.handleFilter(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	if len(a.tabs[_reviewTab].rows) != 1 || a.tabs[_reviewTab].rows[0].id != human.id || len(a.tabs[_dependabotTab].rows) != 1 {
		t.Fatal("repository filter should apply to both tabs")
	}
	a.editFilter()
	a.handleFilter(tcell.NewEventKey(tcell.KeyCtrlU, 0, tcell.ModNone))
	a.handleFilter(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	if len(a.tabs[_reviewTab].rows) != 2 {
		t.Fatal("clearing the filter should restore fetched rows")
	}
}
