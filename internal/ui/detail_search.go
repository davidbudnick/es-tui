package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// detailMatchStyle paints matched substrings in the document detail view.
var detailMatchStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("220"))

// findDetailMatches returns the indexes of lines containing q, case-insensitively.
func findDetailMatches(lines []string, q string) []int {
	if q == "" {
		return nil
	}
	q = strings.ToLower(q)
	var out []int
	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), q) {
			out = append(out, i)
		}
	}
	return out
}

// highlightDetailMatches renders line plain with every case-insensitive occurrence of q highlighted.
func highlightDetailMatches(line, q string) string {
	src := []rune(line)
	low := []rune(strings.ToLower(line))
	ql := []rune(strings.ToLower(q))
	if len(ql) == 0 || len(low) != len(src) {
		return normalStyle.Render(line)
	}
	var b strings.Builder
	start := 0
	for i := 0; i+len(ql) <= len(low); {
		if string(low[i:i+len(ql)]) != string(ql) {
			i++
			continue
		}
		if i > start {
			b.WriteString(normalStyle.Render(string(src[start:i])))
		}
		b.WriteString(detailMatchStyle.Render(string(src[i : i+len(ql)])))
		i += len(ql)
		start = i
	}
	if start < len(src) {
		b.WriteString(normalStyle.Render(string(src[start:])))
	}
	return b.String()
}

// setDetailQuery stores q and recomputes its matches over the wrapped detail lines.
func (m *Model) setDetailQuery(q string) {
	m.syncDocumentDetailScroll()
	m.detailQuery = q
	m.detailMatches = findDetailMatches(m.DetailLinesCache, q)
}

// clearDetailSearch closes the detail search input and drops its query and matches.
func (m *Model) clearDetailSearch() {
	m.detailQuery, m.detailMatches = "", nil
	if m.Inputs != nil {
		m.Inputs.DetailSearch.Blur()
		m.Inputs.DetailSearch.SetValue("")
	}
}

// jumpDetailMatch moves the cursor to the first match at or after it (dir 0), the next (1), or the previous (-1), wrapping around.
func (m Model) jumpDetailMatch(dir int) Model {
	n := len(m.detailMatches)
	if n == 0 {
		return m
	}
	var i int
	switch dir {
	case 0:
		i = sort.SearchInts(m.detailMatches, m.DetailCursor) % n
	case 1:
		i = sort.SearchInts(m.detailMatches, m.DetailCursor+1) % n
	default:
		i = (sort.SearchInts(m.detailMatches, m.DetailCursor) - 1 + n) % n
	}
	m.DetailCursor = m.detailMatches[i]
	m.syncDocumentDetailScroll()
	return m
}

// isDetailMatch reports whether line abs is one of the current matches.
func (m Model) isDetailMatch(abs int) bool {
	i := sort.SearchInts(m.detailMatches, abs)
	return i < len(m.detailMatches) && m.detailMatches[i] == abs
}

// detailMatchIndicator returns "match i/n" when the cursor is on a match, "n matches" otherwise, or "no matches".
func (m Model) detailMatchIndicator() string {
	n := len(m.detailMatches)
	if n == 0 {
		return "no matches"
	}
	if i := sort.SearchInts(m.detailMatches, m.DetailCursor); i < n && m.detailMatches[i] == m.DetailCursor {
		return fmt.Sprintf("match %d/%d", i+1, n)
	}
	return fmt.Sprintf("%d matches", n)
}

// detailSearchLine renders the search input or the kept query with its match indicator, or "" when search is off.
func (m Model) detailSearchLine() string {
	if m.Inputs == nil {
		return ""
	}
	focused := m.Inputs.DetailSearch.Focused()
	if !focused && m.detailQuery == "" {
		return ""
	}
	query := keyStyle.Render("/") + normalStyle.Render(m.detailQuery)
	if focused {
		query = m.Inputs.DetailSearch.View()
	}
	if m.detailQuery == "" {
		return query
	}
	return query + "  " + dimStyle.Render(m.detailMatchIndicator())
}

// handleDetailSearchInput routes keys to the focused detail search input and updates matches live.
func (m Model) handleDetailSearchInput(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		m.Inputs.DetailSearch.Blur()
		return m, nil
	case "esc":
		m.clearDetailSearch()
		return m, nil
	}
	before := m.Inputs.DetailSearch.Value()
	var cmd tea.Cmd
	m.Inputs.DetailSearch, cmd = m.Inputs.DetailSearch.Update(msg)
	if q := m.Inputs.DetailSearch.Value(); q != before {
		m.setDetailQuery(q)
		m = m.jumpDetailMatch(0)
	}
	return m, cmd
}
