package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	_reviewTab = iota
	_mineTab
	_dependabotTab
)

var _tabNames = [...]string{
	_reviewTab:     "Need to review",
	_mineTab:       "Mine",
	_dependabotTab: "Dependabot",
}

type searchResult struct {
	pulls []pull
	at    time.Time
	err   error
}

type listedPull struct {
	pull
	reasons []string
}

type tab struct {
	rows               []listedPull
	selected, top      int
	pending            int
	hasResults         bool
	lastRefresh        time.Time
	refreshQueued      bool
	approvalGeneration uint64
	cancelApprovals    context.CancelFunc
}

type refreshTrigger uint8

const (
	_automaticRefresh refreshTrigger = iota + 1
	_manualRefresh
)

type searchUpdate struct {
	index  int
	result searchResult
}

type approvalBatch struct {
	tab        int
	generation uint64
	summaries  map[pullID]approvalSummary
}

type detailResult struct {
	request uint64
	data    detail
	body    string
	err     error
}

type commentResult struct {
	request  uint64
	comments []pullComment
	err      error
}

type openDetail struct {
	row             listedPull
	data            *detail
	body            string
	err             error
	loading         bool
	scroll          int
	showComments    bool
	comments        []pullComment
	commentsErr     error
	commentsLoading bool
}

type inbox struct {
	approvals               map[pullID]approvalSummary
	approvalUpdates         chan approvalBatch
	ctx                     context.Context
	screen                  tcell.Screen
	queries                 []search
	limit                   int
	results                 []searchResult
	updates                 chan searchUpdate
	details                 chan detailResult
	commentUpdates          chan commentResult
	browserErrors           chan error
	browserError            error
	tabs                    [len(_tabNames)]tab
	active                  int
	interval                time.Duration
	view                    *openDetail
	request                 uint64
	cancelDetail            context.CancelFunc
	mouseDown               bool
	tabHits                 []tabHit
	tabsAt                  int
	repoFilter, filterInput string
	editingFilter           bool
	excludeDependabot       bool
	workers                 sync.WaitGroup
	readCommentCounts       map[pullID]int
}

type inboxOptions struct {
	limit             int
	excludeDependabot bool
}

func runInbox(ctx context.Context, screen tcell.Screen, queries []search, opts inboxOptions, interval time.Duration) {
	ctx, cancel := context.WithCancel(ctx)
	app := newInbox(ctx, screen, queries, opts)
	events := make(chan tcell.Event)
	eventsDone := make(chan struct{})
	go func() {
		defer close(eventsDone)
		screen.ChannelEvents(events, ctx.Done())
	}()
	defer func() {
		cancel()
		app.workers.Wait()
		<-eventsDone
	}()
	app.run(events, interval)
}

func newInbox(ctx context.Context, screen tcell.Screen, queries []search, opts inboxOptions) *inbox {
	return &inbox{
		ctx:               ctx,
		screen:            screen,
		queries:           queries,
		limit:             opts.limit,
		results:           make([]searchResult, len(queries)),
		updates:           make(chan searchUpdate),
		details:           make(chan detailResult),
		commentUpdates:    make(chan commentResult),
		browserErrors:     make(chan error),
		approvals:         make(map[pullID]approvalSummary),
		approvalUpdates:   make(chan approvalBatch),
		readCommentCounts: make(map[pullID]int),
		excludeDependabot: opts.excludeDependabot,
	}
}

func (a *inbox) refresh(tabIndex int, trigger refreshTrigger) {
	current := &a.tabs[tabIndex]
	if current.pending > 0 {
		current.refreshQueued = current.refreshQueued || trigger == _manualRefresh
		return
	}
	var indices []int
	for i, query := range a.queries {
		if query.tab == tabIndex {
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 {
		return
	}
	current.pending = len(indices)
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		for _, i := range indices {
			if a.ctx.Err() != nil {
				return
			}
			pulls, err := fetchSearch(a.ctx, a.queries[i], a.limit)
			result := searchResult{pulls: pulls, at: time.Now(), err: err}
			select {
			case a.updates <- searchUpdate{index: i, result: result}:
			case <-a.ctx.Done():
				return
			}
		}
	}()
}

func (a *inbox) applySearch(index int, result searchResult) {
	if result.err != nil {
		a.results[index].err = result.err
		return
	}
	tabIndex := a.queries[index].tab
	a.results[index] = result
	if !result.at.IsZero() {
		a.tabs[tabIndex].hasResults = true
	}
	a.rebuildTab(tabIndex)
}

func (a *inbox) receiveSearch(update searchUpdate) {
	tabIndex := a.queries[update.index].tab
	current := &a.tabs[tabIndex]
	a.applySearch(update.index, update.result)
	current.pending--
	if current.pending > 0 {
		return
	}
	current.lastRefresh = update.result.at
	if current.refreshQueued {
		current.refreshQueued = false
		a.refresh(tabIndex, _manualRefresh)
		return
	}
	a.loadApprovals(tabIndex)
}

func (a *inbox) loadApprovals(tabIndex int) {
	current := &a.tabs[tabIndex]
	if current.cancelApprovals != nil {
		current.cancelApprovals()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	current.cancelApprovals = cancel
	current.approvalGeneration++
	generation := current.approvalGeneration

	var ids []pullID
	seen := make(map[pullID]bool)
	for i, result := range a.results {
		if a.queries[i].tab != tabIndex {
			continue
		}
		for _, pr := range result.pulls {
			if seen[pr.id] {
				continue
			}
			ids = append(ids, pr.id)
			seen[pr.id] = true
		}
	}
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		const batchSize = 25
		for start := 0; start < len(ids) && ctx.Err() == nil; start += batchSize {
			summaries := fetchApprovals(ctx, ids[start:min(start+batchSize, len(ids))])
			select {
			case a.approvalUpdates <- approvalBatch{tab: tabIndex, generation: generation, summaries: summaries}:
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (a *inbox) rebuildTabs() {
	for index := range a.tabs {
		a.rebuildTab(index)
	}
}

func (a *inbox) rebuildTab(index int) {
	current := &a.tabs[index]
	var selected pullID
	if len(current.rows) > 0 {
		selected = current.rows[current.selected].id
	}
	merged := make(map[pullID]listedPull)
	for i, query := range a.queries {
		if query.tab != index {
			continue
		}
		for _, pr := range a.results[i].pulls {
			if !strings.Contains(pr.id.repository, a.repoFilter) {
				continue
			}
			if index == _reviewTab && a.excludeDependabot && isDependabot(pr.author) {
				continue
			}
			row, exists := merged[pr.id]
			if !exists || pr.updated.After(row.updated) {
				row.pull = pr
			}
			row.reasons = append(row.reasons, query.reason)
			merged[pr.id] = row
		}
	}
	current.rows = current.rows[:0]
	for _, row := range merged {
		current.rows = append(current.rows, row)
	}
	sort.Slice(current.rows, func(i, j int) bool {
		left, right := current.rows[i], current.rows[j]
		if left.updated.Equal(right.updated) {
			return left.id.url() < right.id.url()
		}
		return left.updated.After(right.updated)
	})
	current.selected = max(0, min(current.selected, len(current.rows)-1))
	for i, row := range current.rows {
		if row.id == selected {
			current.selected = i
			break
		}
	}
}

func (a *inbox) closeDetail() {
	if a.cancelDetail != nil {
		a.cancelDetail()
		a.cancelDetail = nil
	}
	if a.view != nil {
		a.view = nil
		a.screen.EnableMouse(tcell.MouseButtonEvents)
	}
}

func (a *inbox) loadDetail() {
	if a.cancelDetail != nil {
		a.cancelDetail()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelDetail = cancel
	a.view.loading = true
	a.view.commentsLoading = true
	a.view.commentsErr = nil
	a.view.err = nil
	a.request++
	request, id := a.request, a.view.row.id
	width, _ := a.screen.Size()
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		data, err := fetchDetail(ctx, id)
		result := detailResult{request: request, data: data, err: err}
		if err == nil {
			result.body = renderDescription(ctx, data.Body, width)
		}
		select {
		case a.details <- result:
		case <-ctx.Done():
			return
		}
		if err == nil {
			comments, err := fetchComments(ctx, id)
			select {
			case a.commentUpdates <- commentResult{request: request, comments: comments, err: err}:
			case <-ctx.Done():
			}
		}
	}()
}

func (a *inbox) markCommentsRead() {
	view := a.view
	if view.showComments && !view.commentsLoading && view.data != nil && view.err == nil && view.commentsErr == nil {
		a.readCommentCounts[view.row.id] = len(view.comments)
	}
}

func (a *inbox) openSelected() {
	current := &a.tabs[a.active]
	if len(current.rows) == 0 {
		return
	}
	a.view = &openDetail{row: current.rows[current.selected]}
	// Let the terminal or multiplexer handle drag selection in PR details.
	a.screen.DisableMouse()
	a.mouseDown = false
	a.loadDetail()
}

func (a *inbox) status() string {
	var oldest time.Time
	var issues []string
	successes, failures := 0, 0
	limited := false
	for i, query := range a.queries {
		if query.tab != a.active {
			continue
		}
		result := a.results[i]
		if !result.at.IsZero() {
			successes++
			if oldest.IsZero() || result.at.Before(oldest) {
				oldest = result.at
			}
		}
		if result.err != nil {
			failures++
			issues = append(issues, query.reason+": "+result.err.Error())
		}
		limited = limited || len(result.pulls) >= a.limit
	}
	if a.tabs[a.active].pending > 0 {
		issues = append([]string{"Refreshing..."}, issues...)
	}
	if successes > 0 {
		issues = append([]string{"Updated " + oldest.Local().Format("Jan 2 15:04")}, issues...)
	}
	if failures > 0 {
		if successes == 0 {
			issues = append([]string{"Fetch failed"}, issues...)
		} else {
			issues = append([]string{"Update incomplete"}, issues...)
		}
	}
	if limited {
		issues = append([]string{fmt.Sprintf("Limit reached (%d per search)", a.limit)}, issues...)
	}
	return strings.Join(issues, " | ")
}

func (a *inbox) changeTab(index int) {
	a.closeDetail()
	a.active = (index + len(a.tabs)) % len(a.tabs)
	current := &a.tabs[a.active]
	if current.lastRefresh.IsZero() || (a.interval > 0 && time.Since(current.lastRefresh) >= a.interval) {
		a.refresh(a.active, _automaticRefresh)
	}
}

func (a *inbox) move(delta int) {
	if a.view != nil {
		a.view.scroll = max(0, a.view.scroll+delta)
		return
	}
	current := &a.tabs[a.active]
	current.selected = max(0, min(current.selected+delta, len(current.rows)-1))
}

func (a *inbox) run(events <-chan tcell.Event, interval time.Duration) {
	a.interval = interval
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer a.closeDetail()
	a.refresh(a.active, _automaticRefresh)
	for {
		a.draw()
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.refresh(a.active, _automaticRefresh)
		case update := <-a.updates:
			a.receiveSearch(update)
		case result := <-a.details:
			if a.view != nil && a.request == result.request {
				a.view.loading = false
				a.view.err = result.err
				if result.err == nil {
					a.view.data = &result.data
					a.view.body = result.body
				} else {
					a.view.commentsLoading = false
					a.view.commentsErr = result.err
				}
			}
		case result := <-a.commentUpdates:
			if a.view != nil && a.request == result.request {
				a.view.commentsLoading = false
				a.view.commentsErr = result.err
				if result.err == nil {
					a.view.comments = result.comments
					a.markCommentsRead()
				}
			}
		case batch := <-a.approvalUpdates:
			if batch.generation == a.tabs[batch.tab].approvalGeneration {
				for id, summary := range batch.summaries {
					a.approvals[id] = summary
				}
			}
		case a.browserError = <-a.browserErrors:
		case event, ok := <-events:
			if !ok || !a.handle(event) {
				return
			}
		}
	}
}
