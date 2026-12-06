package model

import (
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Ahmed9ali/Pascal/internal/ui/util"
	uv "github.com/charmbracelet/ultraviolet"
)

type tabEntry struct {
	id    string
	title string
}

type tabHit struct {
	x0, x1           int // whole tab
	closeX0, closeX1 int // the x zone
	id               string
	isNew            bool
	virtual          bool // the blank "new chat" tab
}

func tabLabel(title string, max int, closable bool) string {
	switch title {
	case "", "New Session", "Untitled Session":
		title = "New chat"
	}
	title = strings.Join(strings.Fields(title), " ")
	r := []rune(title)
	if len(r) > max {
		r = append(r[:max-1], '…')
	}
	if closable {
		return " " + string(r) + " × "
	}
	return " " + string(r) + " "
}

// drawTabs draws the session tab row on the top row of the screen.
func (m *UI) drawTabs(scr uv.Screen) {
	m.tabHits = m.tabHits[:0]
	activeID := ""
	if m.session != nil {
		activeID = m.session.ID
		if m.pendingClose != "" && activeID != m.pendingClose {
			m.pendingClose = ""
		}
		found := false
		for i := range m.tabs {
			if m.tabs[i].id == activeID {
				m.tabs[i].title = m.tabTitleFor(m.session.ID, m.session.Title)
				found = true
			}
		}
		if !found && activeID != m.pendingClose {
			m.tabs = append(m.tabs, tabEntry{id: activeID, title: m.tabTitleFor(activeID, m.session.Title)})
		}
	}
	visible := append([]tabEntry(nil), m.tabs...)
	if m.session == nil && len(visible) > 0 {
		visible = append(visible, tabEntry{id: ""})
	}
	if len(visible) == 0 {
		return
	}

	width := scr.Bounds().Dx()
	t := m.com.Styles
	maxTitle := 14
	fits := func() bool {
		total := 1 + lipgloss.Width(" + ")
		for _, tab := range visible {
			total += lipgloss.Width(tabLabel(tab.title, maxTitle, tab.id != "" && tab.id == activeID)) + 1
		}
		return total <= width
	}
	for !fits() {
		if maxTitle > 4 {
			maxTitle -= 2
			continue
		}
		if len(visible) <= 1 {
			break
		}
		drop := 0
		if visible[0].id == activeID {
			drop = 1
		}
		visible = append(visible[:drop], visible[drop+1:]...)
	}

	x := 1
	var b strings.Builder
	b.WriteString(" ")
	for _, tab := range visible {
		closable := tab.id != "" && tab.id == activeID
		label := tabLabel(tab.title, maxTitle, closable)
		style := t.Button.Blurred
		if tab.id == activeID {
			style = t.Button.Focused
		}
		w := lipgloss.Width(label)
		hit := tabHit{x0: x, x1: x + w, closeX0: x + w + 1, closeX1: x + w + 1,
			id: tab.id, virtual: tab.id == ""}
		if closable {
			hit.closeX0, hit.closeX1 = x+w-3, x+w
		}
		m.tabHits = append(m.tabHits, hit)
		b.WriteString(style.Render(label))
		b.WriteString(" ")
		x += w + 1
	}
	m.tabHits = append(m.tabHits, tabHit{x0: x, x1: x + 3, isNew: true})
	b.WriteString(t.Button.Blurred.Render(" + "))
	uv.NewStyledString(b.String()).Draw(scr, image.Rect(0, 0, width, 1))
}

func (m *UI) closeTab(h tabHit) tea.Cmd {
	if h.virtual {
		if len(m.tabs) == 0 {
			return nil
		}
		return m.loadSession(m.tabs[len(m.tabs)-1].id)
	}
	idx := -1
	for i := range m.tabs {
		if m.tabs[i].id == h.id {
			idx = i
		}
	}
	if idx < 0 {
		return nil
	}
	isActive := m.session != nil && m.session.ID == h.id
	if isActive && m.isAgentBusy() {
		return util.ReportWarn("Agent is busy, please wait before closing this tab...")
	}
	m.tabs = append(m.tabs[:idx], m.tabs[idx+1:]...)
	if !isActive {
		return nil
	}
	m.pendingClose = h.id
	if len(m.tabs) == 0 {
		return m.newSession()
	}
	next := idx - 1
	if next < 0 {
		next = 0
	}
	return m.loadSession(m.tabs[next].id)
}

// handleTabClick handles a click on the tab row.
func (m *UI) handleTabClick(msg tea.MouseClickMsg) (tea.Cmd, bool) {
	if msg.Y != 0 || len(m.tabHits) == 0 {
		return nil, false
	}
	busy := util.ReportWarn("Agent is busy, please wait before switching sessions...")
	for _, h := range m.tabHits {
		if msg.X < h.x0 || msg.X >= h.x1 {
			continue
		}
		if h.isNew {
			if m.session == nil {
				return nil, true
			}
			if m.isAgentBusy() {
				return busy, true
			}
			return m.newSession(), true
		}
		if msg.X >= h.closeX0 {
			return m.closeTab(h), true
		}
		if h.virtual || (m.session != nil && m.session.ID == h.id) {
			return nil, true
		}
		if m.isAgentBusy() {
			return busy, true
		}
		return m.loadSession(h.id), true
	}
	return nil, false
}

// tabTitleFor prefers the generated title, then the first message sent.
func (m *UI) tabTitleFor(id, title string) string {
	switch title {
	case "", "New Session", "Untitled Session":
		if first, ok := m.tabFirst[id]; ok && strings.TrimSpace(first) != "" {
			return first
		}
	}
	return title
}
