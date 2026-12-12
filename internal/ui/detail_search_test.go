package ui

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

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

func TestFindDetailMatches(t *testing.T) {
	lines := []string{"{", `"a": "Apple"`, `"b": "banana"`, `"c": "pineapple"`, "}"}
	tests := []struct {
		name string
		q    string
		want []int
	}{
		{"empty query", "", nil},
		{"case insensitive", "APPLE", []int{1, 3}},
		{"single", "ban", []int{2}},
		{"brace", "}", []int{4}},
		{"none", "kiwi", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findDetailMatches(lines, tt.q); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestHighlightDetailMatches(t *testing.T) {
	tests := []struct {
		name, line, q string
	}{
		{"middle", `"a": "Apple pie"`, "apple"},
		{"repeat", "abab", "ab"},
		{"empty query", "abc", ""},
		{"no match", "abc", "z"},
		{"rune count changes", "İx", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := highlightDetailMatches(tt.line, tt.q)
			if stripANSI(got) != tt.line {
				t.Fatalf("text changed: %q", stripANSI(got))
			}
		})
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
