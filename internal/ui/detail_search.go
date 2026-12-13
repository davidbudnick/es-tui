package ui

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// detailMatchStyle paints matched substrings in the document detail view.
var detailMatchStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("220"))

// lowerRunes lowercases s rune by rune so indexes stay aligned with the original.
func lowerRunes(s string) []rune {
	r := []rune(s)
	for i, c := range r {
		r[i] = unicode.ToLower(c)
	}
	return r
}

// findDetailHits searches each unwrapped line for q, case-insensitively, and maps every match to rune ranges on the rows wrapPlainLines produces at width.
func findDetailHits(lines []string, width int, q string) (rows []int, hits map[int][][2]int) {
	ql := lowerRunes(q)
	if len(ql) == 0 {
		return nil, nil
	}
	width = max(width, 8)
	hits = map[int][][2]int{}
	base := 0
	for _, line := range lines {
		low := lowerRunes(line)
		for i := 0; i+len(ql) <= len(low); {
			if string(low[i:i+len(ql)]) != string(ql) {
				i++
				continue
			}
			end := i + len(ql)
			for r := i / width; r <= (end-1)/width; r++ {
				row := base + r
				hits[row] = append(hits[row], [2]int{max(i, r*width) - r*width, min(end, (r+1)*width) - r*width})
			}
			i = end
		}
		base += max(len(low)-1, 0)/width + 1
	}
	for row := range hits {
		rows = append(rows, row)
	}
	sort.Ints(rows)
	return rows, hits
}

// renderDetailHits renders line in base with the rune ranges in hits painted by detailMatchStyle.
func renderDetailHits(line string, hits [][2]int, base lipgloss.Style) string {
	src := []rune(line)
	var b strings.Builder
	start := 0
	for _, h := range hits {
		h[0], h[1] = max(h[0], start), min(h[1], len(src))
		if h[0] >= h[1] {
			continue
		}
		if h[0] > start {
			b.WriteString(base.Render(string(src[start:h[0]])))
		}
		b.WriteString(detailMatchStyle.Render(string(src[h[0]:h[1]])))
		start = h[1]
	}
	if start < len(src) {
		b.WriteString(base.Render(string(src[start:])))
	}
	return b.String()
}

// recomputeDetailMatches searches the unwrapped DetailBody for detailQuery at the cached wrap width.
func (m *Model) recomputeDetailMatches() {
	lines := []string{"(empty)"}
	if m.DetailBody != "" {
		lines = strings.Split(m.DetailBody, "\n")
	}
	m.detailMatches, m.detailHits = findDetailHits(lines, m.DetailWrapWidth, m.detailQuery)
}

// setDetailQuery stores q and recomputes its matches over the unwrapped detail body.
func (m *Model) setDetailQuery(q string) {
	m.syncDocumentDetailScroll()
	m.detailQuery = q
	m.recomputeDetailMatches()
}

// clearDetailSearch closes the detail search input and drops its query and matches.
func (m *Model) clearDetailSearch() {
	m.detailQuery, m.detailMatches, m.detailHits = "", nil, nil
	if m.Inputs != nil {
		m.Inputs.DetailSearch.Blur()
		m.Inputs.DetailSearch.SetValue("")
	}
}

// jumpDetailMatch moves the cursor to the first match at or after it (dir 0), the next (1), or the previous (-1), wrapping around.
func (m Model) jumpDetailMatch(dir int) Model {
	m.syncDocumentDetailScroll()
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
