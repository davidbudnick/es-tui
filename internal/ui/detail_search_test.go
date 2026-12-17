package ui

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/davidbudnick/es-tui/internal/types"
)

// ansiRe matches terminal SGR escape sequences.
var ansiRe = regexp.MustCompile("\x1b\\[[0-9;:]*m")

// stripANSI removes SGR escape sequences from s.
func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

// detailSearchModel returns a model on document detail with a five-line JSON body.
func detailSearchModel(t *testing.T) Model {
	t.Helper()
	m, _ := testModel(t)
	m.Width, m.Height = 120, 40
	m.Screen = types.ScreenDocumentDetail
	m.CurrentDocument = &types.Document{ID: "1", Index: "fruit", Raw: `{"a":"apple","b":"banana","c":"Apple pie"}`}
	m.syncDocumentDetailScroll()
	return m
}

// typeKeys sends each key through the key handler.
func typeKeys(m Model, keys ...string) Model {
	for _, k := range keys {
		m = applyKey(m, k)
	}
	return m
}

func TestFindDetailHits(t *testing.T) {
	lines := []string{"{", `"a": "Apple"`, `"b": "banana"`, `"c": "pineapple"`, "}"}
	tests := []struct {
		name     string
		lines    []string
		width    int
		q        string
		wantRows []int
		wantHits map[int][][2]int
	}{
		{"empty query", lines, 80, "", nil, nil},
		{"case insensitive", lines, 80, "APPLE", []int{1, 3}, map[int][][2]int{1: {{6, 11}}, 3: {{10, 15}}}},
		{"single", lines, 80, "ban", []int{2}, map[int][][2]int{2: {{6, 9}}}},
		{"none", lines, 80, "kiwi", nil, map[int][][2]int{}},
		{"repeat", []string{"abab"}, 80, "ab", []int{0}, map[int][][2]int{0: {{0, 2}, {2, 4}}}},
		{"split across wrap", []string{"abcdefghij"}, 8, "ghij", []int{0, 1}, map[int][][2]int{0: {{6, 8}}, 1: {{0, 2}}}},
		{"rows after wrapped line", []string{"0123456789", "", "xx"}, 8, "xx", []int{3}, map[int][][2]int{3: {{0, 2}}}},
		{"narrow width clamps to wrap minimum", []string{"abcdefghij"}, 2, "hi", []int{0, 1}, map[int][][2]int{0: {{7, 8}}, 1: {{0, 1}}}},
		{"rune count changes when lowered", []string{"İx"}, 80, "x", []int{0}, map[int][][2]int{0: {{1, 2}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, hits := findDetailHits(tt.lines, tt.width, tt.q)
			if !reflect.DeepEqual(rows, tt.wantRows) || !reflect.DeepEqual(hits, tt.wantHits) {
				t.Fatalf("got %v %v want %v %v", rows, hits, tt.wantRows, tt.wantHits)
			}
		})
	}
}

func TestRenderDetailHits(t *testing.T) {
	tests := []struct {
		name, line string
		hits       [][2]int
		want       string
	}{
		{"middle", `"a": "Apple pie"`, [][2]int{{6, 11}}, detailMatchStyle.Render("Apple")},
		{"start and end", "abab", [][2]int{{0, 2}, {2, 4}}, detailMatchStyle.Render("ab")},
		{"none", "abc", nil, normalStyle.Render("abc")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderDetailHits(tt.line, tt.hits, normalStyle)
			if stripANSI(got) != tt.line || !strings.Contains(got, tt.want) {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestDetailSearchStableAcrossWidths(t *testing.T) {
	word := "needleword"
	raw := `{"u":"https://example.com/` + strings.Repeat("path/", 30) + word + `/` + strings.Repeat("x", 40) + word + `"}`
	for w := 60; w <= 200; w++ {
		m, _ := testModel(t)
		m.Width, m.Height = w, 40
		m.Screen = types.ScreenDocumentDetail
		m.CurrentDocument = &types.Document{ID: "1", Index: "i", Raw: raw}
		m = typeKeys(m, append([]string{"/"}, strings.Split(word, "")...)...)
		total := 0
		for _, hs := range m.detailHits {
			for _, h := range hs {
				total += h[1] - h[0]
			}
		}
		if total != 2*len(word) || len(m.detailMatches) == 0 {
			t.Fatalf("width %d: highlighted %d runes over rows %v", w, total, m.detailMatches)
		}
	}
}

func TestDetailSearchHighlightsSelectedRow(t *testing.T) {
	m, _ := testModel(t)
	m.Width, m.Height = 120, 40
	m.Screen = types.ScreenDocumentDetail
	m.CurrentDocument = &types.Document{ID: "1", Index: "i", Raw: `{"a":"apple"}`}
	m = typeKeys(m, "/", "a", "p", "p", "l", "e", "enter")
	if !reflect.DeepEqual(m.detailMatches, []int{m.DetailCursor}) {
		t.Fatalf("cursor %d matches %v", m.DetailCursor, m.detailMatches)
	}
	out := m.viewDocumentDetail()
	if !strings.Contains(out, detailMatchStyle.Render("apple")) {
		t.Fatalf("match on selected row not highlighted:\n%s", out)
	}
	if !strings.Contains(out, selectedStyle.Render(`"`)) {
		t.Fatalf("selected row lost selection band:\n%s", out)
	}
}

func TestDetailSearchKeys(t *testing.T) {
	tests := []struct {
		name       string
		keys       []string
		wantCursor int
		wantQuery  string
		wantFocus  bool
		wantScreen types.Screen
	}{
		{"slash focuses", []string{"/"}, 0, "", true, types.ScreenDocumentDetail},
		{"typing jumps to first match", []string{"/", "a", "p", "p"}, 1, "app", true, types.ScreenDocumentDetail},
		{"typing finds later match", []string{"/", "p", "i", "e"}, 3, "pie", true, types.ScreenDocumentDetail},
		{"question mark types into input", []string{"/", "?"}, 0, "?", true, types.ScreenDocumentDetail},
		{"enter keeps query", []string{"/", "a", "p", "p", "enter"}, 1, "app", false, types.ScreenDocumentDetail},
		{"esc while typing clears", []string{"/", "a", "p", "p", "esc"}, 1, "", false, types.ScreenDocumentDetail},
		{"n next", []string{"/", "a", "p", "p", "enter", "n"}, 3, "app", false, types.ScreenDocumentDetail},
		{"n wraps", []string{"/", "a", "p", "p", "enter", "n", "n"}, 1, "app", false, types.ScreenDocumentDetail},
		{"N wraps back", []string{"/", "a", "p", "p", "enter", "N"}, 3, "app", false, types.ScreenDocumentDetail},
		{"N previous", []string{"/", "a", "p", "p", "enter", "N", "N"}, 1, "app", false, types.ScreenDocumentDetail},
		{"n without matches stays", []string{"j", "j", "n"}, 2, "", false, types.ScreenDocumentDetail},
		{"no match keeps cursor", []string{"j", "/", "z"}, 1, "z", true, types.ScreenDocumentDetail},
		{"esc without input goes back", []string{"/", "a", "enter", "esc"}, 0, "", false, types.ScreenDocuments},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := typeKeys(detailSearchModel(t), tt.keys...)
			if m.DetailCursor != tt.wantCursor {
				t.Errorf("cursor %d want %d", m.DetailCursor, tt.wantCursor)
			}
			if m.detailQuery != tt.wantQuery {
				t.Errorf("query %q want %q", m.detailQuery, tt.wantQuery)
			}
			if m.Inputs.DetailSearch.Focused() != tt.wantFocus {
				t.Errorf("focused %v want %v", m.Inputs.DetailSearch.Focused(), tt.wantFocus)
			}
			if m.Screen != tt.wantScreen {
				t.Errorf("screen %v want %v", m.Screen, tt.wantScreen)
			}
		})
	}
}

func TestDetailSearchRewrapRecomputesMatches(t *testing.T) {
	m := typeKeys(detailSearchModel(t), "/", "a", "p", "p", "enter")
	m.detailMatches = nil
	m.Width = 90
	m.syncDocumentDetailScroll()
	if !reflect.DeepEqual(m.detailMatches, []int{1, 3}) {
		t.Fatalf("matches %v", m.detailMatches)
	}
}

func TestDetailSearchNilInputs(t *testing.T) {
	m := detailSearchModel(t)
	m.Inputs = nil
	m = typeKeys(m, "/", "n")
	if m.detailSearchLine() != "" || m.Screen != types.ScreenDocumentDetail {
		t.Fatalf("unexpected state: %q %v", m.detailSearchLine(), m.Screen)
	}
}

func TestDetailSearchView(t *testing.T) {
	tests := []struct {
		name    string
		keys    []string
		want    []string
		notWant []string
	}{
		{"off", nil, []string{"/  search", "n/N  next/prev"}, []string{"match", "Search document..."}},
		{"input open", []string{"/"}, []string{"Search document..."}, []string{"match"}},
		{"on match", []string{"/", "a", "p", "p", "enter"}, []string{"/app", "match 1/2", `"Apple pie"`}, nil},
		{"off match", []string{"/", "a", "p", "p", "enter", "k"}, []string{"2 matches"}, nil},
		{"no matches", []string{"/", "z", "z"}, []string{"no matches"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := stripANSI(typeKeys(detailSearchModel(t), tt.keys...).viewDocumentDetail())
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(out, w) {
					t.Errorf("unexpected %q in:\n%s", w, out)
				}
			}
		})
	}
}

func TestDetailSearchHighlightsMatchLine(t *testing.T) {
	m := typeKeys(detailSearchModel(t), "/", "a", "p", "p", "enter")
	out := m.viewDocumentDetail()
	if !strings.Contains(out, detailMatchStyle.Render("App")) {
		t.Fatalf("match on non-cursor line not highlighted:\n%s", out)
	}
	if !strings.Contains(out, m.DetailColoredCache[2]) {
		t.Fatalf("non-matching line lost JSON coloring")
	}
}

func TestDetailSearchResizeAwayThenReturn(t *testing.T) {
	raw := `{"u":"` + strings.Repeat("x", 180) + `needle"}`
	tests := []struct {
		name  string
		leave func(Model) Model
		back  func(Model) Model
	}{
		{"help", func(m Model) Model { return applyKey(m, "?") }, func(m Model) Model { return applyKey(m, "?") }},
		{"editor", func(m Model) Model { return applyKey(m, "e") }, func(m Model) Model {
			nm, _ := m.Update(types.EditorQuitMsg{})
			return nm.(Model)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Width, m.Height = 200, 40
			m.Screen = types.ScreenDocumentDetail
			m.CurrentDocument = &types.Document{ID: "1", Index: "i", Raw: raw}
			m = typeKeys(m, "/", "n", "e", "e", "d", "l", "e", "enter")
			m = tt.leave(m)
			if m.Screen == types.ScreenDocumentDetail {
				t.Fatalf("did not leave detail")
			}
			nm, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 40})
			m = tt.back(nm.(Model))
			if m.Screen != types.ScreenDocumentDetail {
				t.Fatalf("screen %v", m.Screen)
			}
			out := stripANSI(m.viewDocumentDetail())
			if !strings.Contains(out, "1 matches") && !strings.Contains(out, "match 1/1") {
				t.Fatalf("indicator missing:\n%s", out)
			}
		})
	}
}

func TestRenderDetailHitsClampsRanges(t *testing.T) {
	tests := []struct {
		name string
		hits [][2]int
	}{
		{"past end", [][2]int{{2, 9}}},
		{"fully past end", [][2]int{{5, 9}}},
		{"overlapping", [][2]int{{0, 2}, {1, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripANSI(renderDetailHits("abc", tt.hits, normalStyle)); got != "abc" {
				t.Fatalf("got %q", got)
			}
		})
	}
}
