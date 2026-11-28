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
	rows          []listedPull
	selected, top int
}

type approvalBatch struct {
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
	approvals                 map[pullID]approvalSummary
	approvalUpdates           chan approvalBatch
	approvalGeneration        uint64
	cancelApprovals           context.CancelFunc
	ctx                       context.Context
	screen                    tcell.Screen
	queries                   []search
	limit                     int
	results                   []searchResult
	updates                   chan []searchResult
	details                   chan detailResult
	commentUpdates            chan commentResult
	browserErrors             chan error
	browserError              error
	tabs                      [len(_tabNames)]tab
	active                    int
	refreshing, refreshQueued bool
	view                      *openDetail
	request                   uint64
	cancelDetail              context.CancelFunc
	mouseDown                 bool
	tabHits                   []tabHit
	tabsAt                    int
	repoFilter, filterInput   string
	editingFilter             bool
	excludeDependabot         bool
	workers                   sync.WaitGroup
	readCommentCounts         map[pullID]int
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
		updates:           make(chan []searchResult),
		details:           make(chan detailResult),
		commentUpdates:    make(chan commentResult),
		browserErrors:     make(chan error),
		approvals:         make(map[pullID]approvalSummary),
		approvalUpdates:   make(chan approvalBatch),
		readCommentCounts: make(map[pullID]int),
		excludeDependabot: opts.excludeDependabot,
	}
}

func (a *inbox) refresh(manual bool) {
	if a.refreshing {
		a.refreshQueued = a.refreshQueued || manual
		return
	}
	a.refreshing = true
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		results := make([]searchResult, len(a.queries))
		for i, query := range a.queries {
			if a.ctx.Err() != nil {
				return
			}
			pulls, err := fetchSearch(a.ctx, query, a.limit)
			results[i] = searchResult{pulls: pulls, at: time.Now(), err: err}
		}
		select {
		case a.updates <- results:
		case <-a.ctx.Done():
		}
	}()
}

func (a *inbox) apply(results []searchResult) {
	for i, result := range results {
		if result.err != nil {
			a.results[i].err = result.err
			continue
		}
		a.results[i] = result
	}
	a.rebuildTabs()
}

func (a *inbox) loadApprovals() {
	if a.cancelApprovals != nil {
		a.cancelApprovals()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelApprovals = cancel
	a.approvalGeneration++
	generation := a.approvalGeneration

	var ids []pullID
	seen := make(map[pullID]bool)
	for _, result := range a.results {
		for _, pr := range result.pulls {
			if seen[pr.id] {
				continue
			}
			ids = append(ids, pr.id)
			seen[pr.id] = true
		}
	}
	clear(a.approvals)
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		const batchSize = 25
		for start := 0; start < len(ids) && ctx.Err() == nil; start += batchSize {
			summaries := fetchApprovals(ctx, ids[start:min(start+batchSize, len(ids))])
			select {
			case a.approvalUpdates <- approvalBatch{generation: generation, summaries: summaries}:
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (a *inbox) rebuildTabs() {
	for index := range a.tabs {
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
			}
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
	if a.refreshing {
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
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer a.closeDetail()
	a.refresh(false)
	for {
		a.draw()
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.refresh(false)
		case results := <-a.updates:
			a.apply(results)
			a.loadApprovals()
			a.refreshing = false
			if a.refreshQueued {
				a.refreshQueued = false
				a.refresh(true)
			}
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
			if batch.generation == a.approvalGeneration {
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
