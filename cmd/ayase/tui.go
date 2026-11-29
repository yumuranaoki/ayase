package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

var (
	_accent             = tcell.StyleDefault.Foreground(tcell.ColorAqua).Bold(true)
	_titleStyle         = tcell.StyleDefault.Bold(true)
	_muted              = tcell.StyleDefault.Dim(true)
	_success            = tcell.StyleDefault.Foreground(tcell.ColorGreen)
	_warning            = tcell.StyleDefault.Foreground(tcell.ColorYellow)
	_failure            = tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)
	_selectedBackground = tcell.NewHexColor(0x30343b)
	_selectedStyle      = tcell.StyleDefault.Foreground(tcell.NewHexColor(0xf0f3f6)).Background(_selectedBackground).Bold(true)
	_tabStyles          = [...]tcell.Style{
		_reviewTab:     tcell.StyleDefault.Foreground(tcell.ColorYellow),
		_mineTab:       tcell.StyleDefault.Foreground(tcell.ColorAqua),
		_dependabotTab: tcell.StyleDefault.Foreground(tcell.ColorFuchsia),
	}
)

type tabHit struct{ index, start, end int }

func (a *inbox) handle(event tcell.Event) bool {
	switch event := event.(type) {
	case *tcell.EventResize:
		a.screen.Sync()
	case *tcell.EventMouse:
		if a.editingFilter || a.view != nil {
			return true
		}
		x, y := event.Position()
		buttons := event.Buttons()
		switch {
		case buttons&tcell.WheelUp != 0:
			a.move(-1)
		case buttons&tcell.WheelDown != 0:
			a.move(1)
		case buttons&tcell.Button1 != 0 && !a.mouseDown:
			a.click(x, y)
		}
		a.mouseDown = a.view == nil && buttons&tcell.Button1 != 0
	case *tcell.EventKey:
		if a.editingFilter {
			return a.handleFilter(event)
		}
		_, h := a.screen.Size()
		page := max(1, h-4)
		if a.view == nil {
			page = a.visibleListRows(h)
		}
		switch event.Key() {
		case tcell.KeyCtrlC:
			return false
		case tcell.KeyTab:
			a.changeTab(a.active + 1)
		case tcell.KeyBacktab:
			a.changeTab(a.active - 1)
		case tcell.KeyDelete, tcell.KeyBackspace, tcell.KeyBackspace2:
			a.closeDetail()
		case tcell.KeyEnter:
			if a.view == nil {
				a.openSelected()
			}
		case tcell.KeyUp:
			a.move(-1)
		case tcell.KeyDown:
			a.move(1)
		case tcell.KeyPgUp:
			a.move(-page)
		case tcell.KeyPgDn:
			a.move(page)
		case tcell.KeyRune:
			switch event.Rune() {
			case '/':
				a.editFilter()
			case 'q':
				return false
			case 'r':
				a.refresh(a.active, _manualRefresh)
				if a.view != nil {
					a.loadDetail()
				}
			case 'o':
				a.openBrowser()
			case 'c':
				if a.view != nil {
					a.view.showComments = !a.view.showComments
					a.view.scroll = 0
					a.markCommentsRead()
				}
			}
		}
	}
	return true
}

func (a *inbox) editFilter() {
	a.editingFilter = true
	a.filterInput = a.repoFilter
	a.mouseDown = false
}

func (a *inbox) handleFilter(event *tcell.EventKey) bool {
	switch event.Key() {
	case tcell.KeyCtrlC:
		return false
	case tcell.KeyEsc:
		a.editingFilter = false
	case tcell.KeyEnter:
		a.repoFilter = strings.ToLower(strings.TrimSpace(a.filterInput))
		a.editingFilter = false
		a.closeDetail()
		a.rebuildTabs()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		runes := []rune(a.filterInput)
		if len(runes) > 0 {
			a.filterInput = string(runes[:len(runes)-1])
		}
	case tcell.KeyCtrlU:
		a.filterInput = ""
	case tcell.KeyRune:
		if len(a.filterInput) < 256 {
			a.filterInput += string(event.Rune())
		}
	}
	return true
}

func (a *inbox) click(x, y int) {
	if y == 0 && x >= 7 {
		a.editFilter()
		return
	}
	if y >= 1 && y < a.tabsAt {
		rowWidth, _ := a.screen.Size()
		pos := (y-1)*rowWidth + x
		for _, hit := range a.tabHits {
			if pos >= hit.start && pos < hit.end {
				a.changeTab(hit.index)
				return
			}
		}
	}
	_, height := a.screen.Size()
	if a.view == nil && y >= a.tabsAt && y < height-2 {
		offset := y - a.tabsAt
		if offset%_listRowHeight >= _listContentHeight {
			return
		}
		current := &a.tabs[a.active]
		index := current.top + offset/_listRowHeight
		visible := a.visibleListRows(height)
		if index < min(current.top+visible, len(current.rows)) {
			current.selected = index
			a.openSelected()
		}
	}
}

func (a *inbox) openBrowser() {
	var id pullID
	current := &a.tabs[a.active]
	switch {
	case a.view != nil:
		id = a.view.row.id
	case len(current.rows) > 0:
		id = current.rows[current.selected].id
	default:
		return
	}
	a.browserError = nil
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		err := exec.CommandContext(a.ctx, "gh", "pr", "view", id.url(), "--web").Run()
		if err == nil {
			return
		}
		select {
		case a.browserErrors <- err:
		case <-a.ctx.Done():
		}
	}()
}

func (a *inbox) put(x, y int, style tcell.Style, value string) {
	width, height := a.screen.Size()
	if y < 0 || y >= height {
		return
	}
	value, _, _ = strings.Cut(clean(value), "\n")
	graphemes := uniseg.NewGraphemes(value)
	for graphemes.Next() {
		cellWidth := graphemes.Width()
		if cellWidth == 0 {
			continue
		}
		if x+cellWidth > width {
			break
		}
		runes := graphemes.Runes()
		a.screen.SetContent(x, y, runes[0], runes[1:], style)
		x += cellWidth
	}
}

func (a *inbox) drawTabs(width int, height int) {
	x, y := 0, 1
	a.tabHits = a.tabHits[:0]
	for i, name := range _tabNames {
		label := " " + name + " "
		if a.tabs[i].hasResults {
			label += strconv.Itoa(len(a.tabs[i].rows)) + " "
		}
		size := len(label)
		if x > 0 && x+size > width {
			x, y = 0, y+1
		}
		style := _tabStyles[i]
		if i == a.active {
			style = _selectedStyle
		}
		if y < height-2 {
			a.put(x, y, style, label)
			start := (y-1)*width + x
			a.tabHits = append(a.tabHits, tabHit{index: i, start: start, end: start + min(size, width-x)})
		}
		x += size
	}
	a.tabsAt = y + 1
}

func (a *inbox) draw() {
	width, height := a.screen.Size()
	a.screen.Clear()
	if width < 20 || height < 7 {
		a.tabHits = nil
		a.tabsAt = height
		a.put(0, 0, _muted, "Pane too small")
		a.screen.Show()
		return
	}
	a.put(0, 0, _accent, "Ayase")
	filter := a.repoFilter
	if filter == "" {
		filter = "All"
	}
	a.put(7, 0, _accent, "Repo: "+filter)
	a.drawTabs(width, height)
	if a.view != nil {
		a.drawDetail(width, height)
	} else {
		a.drawList(width, height)
	}
	status := a.status()
	if a.browserError != nil {
		status = "Could not open GitHub: " + a.browserError.Error() + " | " + status
	}
	statusStyle := _muted
	if strings.Contains(status, "failed") || strings.Contains(status, "incomplete") || a.browserError != nil {
		statusStyle = _failure
	}
	a.put(0, height-2, statusStyle, status)
	help := "/ Repo  Tab Switch  Enter Open  r Refresh  q Quit"
	if a.view != nil {
		help = "c Comments  Del Back  o GitHub  r Refresh  q Quit"
		if a.view.showComments {
			help = "c Description  Del Back  o GitHub  r Refresh  q Quit"
		}
	}
	if width < len(help) {
		help = "/ Tab Enter r q"
		if a.view != nil {
			help = "c Del o r q"
		}
	}
	if a.editingFilter {
		for x := 0; x < width; x++ {
			a.screen.SetContent(x, height-2, ' ', nil, tcell.StyleDefault)
		}
		input := []rune("Repo: " + a.filterInput + "_")
		for uniseg.StringWidth(string(input)) > width {
			input = input[1:]
		}
		a.put(0, height-2, _accent, string(input))
		help = "Enter Apply  Esc Cancel"
	}
	a.put(0, height-1, _accent, help)
	a.screen.Show()
}

const (
	_listContentHeight = 4
	_listRowGap        = 1
	_listRowHeight     = _listContentHeight + _listRowGap
)

func (a *inbox) visibleListRows(height int) int {
	return max(1, (height-2-a.tabsAt+_listRowGap)/_listRowHeight)
}

func (a *inbox) drawList(width, height int) {
	current := &a.tabs[a.active]
	if len(current.rows) == 0 {
		switch {
		case current.pending > 0:
			a.put(0, a.tabsAt, _muted, "Loading PRs...")
		case current.hasResults:
			a.put(0, a.tabsAt, _muted, "No matching PRs")
		}
		return
	}
	visible := a.visibleListRows(height)
	current.top = min(current.top, current.selected)
	current.top = max(0, max(current.top, current.selected-visible+1))
	end := min(current.top+visible, len(current.rows))
	for i, row := range current.rows[current.top:end] {
		y := a.tabsAt + i*_listRowHeight
		if y >= height-2 {
			break
		}
		style := _tabStyles[a.active].Bold(true)
		timeStyle := _muted
		marker := "  "
		if current.top+i == current.selected {
			marker, style = "> ", _selectedStyle
			timeStyle = _muted.Background(_selectedBackground)
			for x := 0; x < width; x++ {
				a.screen.SetContent(x, y, ' ', nil, style)
			}
		}
		ref := fmt.Sprintf("%s%s #%d", marker, row.id.repository, row.id.number)
		when := row.updated.Local().Format("Jan 2 15:04")
		timeX := width - len(when)
		a.put(0, y, style, truncate(ref, timeX-1))
		a.put(timeX, y, timeStyle, when)
		if y+1 < height-2 {
			a.put(2, y+1, _titleStyle, truncate(row.title, width-2))
		}
		if y+2 >= height-2 {
			continue
		}
		author := "Unknown author"
		if row.author != "" {
			author = "@" + row.author
		}
		meta := author
		if unread := row.comments - a.readCommentCounts[row.id]; unread > 0 {
			meta += "  |  " + strconv.Itoa(unread) + " unread"
		}
		if a.active != _reviewTab {
			meta += "  |  " + a.rowState(row)
		}
		a.put(2, y+2, tcell.StyleDefault, truncate(meta, width-2))
		if approval, ok := a.approvals[row.id]; ok && y+3 < height-2 {
			approvalStyle := tcell.StyleDefault
			if !approval.unavailable && len(approval.names) > 0 {
				approvalStyle = _success
			}
			a.put(2, y+3, approvalStyle, truncate(approval.label(), width-2))
		}
	}
}

func (a *inbox) rowState(row listedPull) string {
	if a.active == 0 {
		return strings.Join(row.reasons, ", ")
	}
	if row.draft {
		return "Draft"
	}
	return "Open"
}

func (a *inbox) drawDetail(width, height int) {
	view := a.view
	row := view.row
	title, author := row.title, row.author
	if view.data != nil {
		title, author = view.data.Title, view.data.Author.Login
	}
	lines := wrap(fmt.Sprintf("%s #%d", row.id.repository, row.id.number), width)
	titleStart := len(lines)
	lines = append(lines, wrap(title, width)...)
	titleEnd := len(lines)
	var text []string
	if author != "" {
		text = append(text, "@"+author)
	}
	text = append(text, a.rowState(row))
	present := false
	for _, item := range a.tabs[a.active].rows {
		present = present || item.id == row.id
	}
	if !present {
		text = append(text, "This PR is no longer in this list.")
	}
	if view.loading {
		text = append(text, "Loading PR details and checks...")
	}
	if view.err != nil {
		text = append(text, "Detail fetch failed: "+view.err.Error())
	}
	if data := view.data; data != nil {
		if data.State != "OPEN" && data.State != "" {
			text = append(text, "GitHub: "+data.State)
		}
		review := strings.ReplaceAll(strings.ToLower(data.ReviewDecision), "_", " ")
		if review == "" {
			review = "No decision"
		}
		text = append(text, "CI: "+data.checks()+" | PR review: "+review)
		if view.showComments {
			text = append(text, "", "Comments", "")
			switch {
			case view.commentsLoading:
				text = append(text, "Loading comments...")
			case view.commentsErr != nil:
				text = append(text, "Comment fetch failed: "+view.commentsErr.Error())
			case len(view.comments) == 0:
				text = append(text, "No comments")
			}
			for _, comment := range view.comments {
				author := "Unknown author"
				if comment.User.Login != "" {
					author = "@" + comment.User.Login
				}
				text = append(text, author+"  "+comment.CreatedAt.Local().Format("2006-01-02 15:04"), comment.Body, "")
			}
		} else {
			text = append(text, "", "Description", "")
			if strings.TrimSpace(data.Body) == "" {
				text = append(text, "No description")
			}
		}
	}
	for _, field := range text {
		lines = append(lines, wrap(field, width)...)
	}
	bodyStart := len(lines)
	var body [][]descriptionCell
	if view.data != nil && !view.showComments && strings.TrimSpace(view.data.Body) != "" {
		body = descriptionLines(view.body, width)
		lines = append(lines, make([]string, len(body))...)
	}
	lines = append(lines, "")
	lines = append(lines, wrap(row.id.url(), width)...)
	page := max(1, height-2-a.tabsAt)
	view.scroll = min(view.scroll, max(0, len(lines)-page))
	for i, line := range lines[view.scroll:min(len(lines), view.scroll+page)] {
		style := tcell.StyleDefault
		lineIndex := view.scroll + i
		if bodyIndex := lineIndex - bodyStart; bodyIndex >= 0 && bodyIndex < len(body) {
			for _, cell := range body[bodyIndex] {
				a.screen.SetContent(cell.x, a.tabsAt+i, cell.runes[0], cell.runes[1:], cell.style)
			}
			continue
		}
		switch {
		case lineIndex >= titleStart && lineIndex < titleEnd:
			style = _titleStyle
		case strings.HasPrefix(line, "CI: Passing"):
			style = _success
		case strings.HasPrefix(line, "CI: Failing"), strings.HasPrefix(line, "Detail fetch failed"), strings.HasPrefix(line, "Comment fetch failed"):
			style = _failure
		case strings.HasPrefix(line, "CI: Pending"):
			style = _warning
		case line == "Description", line == "Comments":
			style = _accent
		}
		a.put(0, a.tabsAt+i, style, line)
	}
}

func truncate(value string, width int) string {
	first, _, _ := strings.Cut(clean(value), "\n")
	if uniseg.StringWidth(first) <= width {
		return first
	}
	return wrap(first, width-1)[0] + "…"
}

func wrap(value string, width int) []string {
	var lines []string
	for _, line := range strings.Split(clean(value), "\n") {
		g := uniseg.NewGraphemes(line)
		var text strings.Builder
		used := 0
		for g.Next() {
			cells := g.Width()
			if used > 0 && used+cells > width {
				lines = append(lines, text.String())
				text.Reset()
				used = 0
			}
			text.WriteString(g.Str())
			used += cells
		}
		lines = append(lines, text.String())
	}
	return lines
}
