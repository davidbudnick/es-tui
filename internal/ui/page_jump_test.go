package ui

import (
	"fmt"
	"testing"

	"github.com/davidbudnick/es-tui/internal/testutil"
	"github.com/davidbudnick/es-tui/internal/types"
)

// makeDocs builds n placeholder documents.
func makeDocs(n int) []types.Document {
	out := make([]types.Document, n)
	for i := range out {
		out[i] = types.Document{Index: "products", ID: fmt.Sprint(i), Raw: `{}`}
	}
	return out
}

func TestLastPageFrom(t *testing.T) {
	tests := []struct {
		total int64
		size  int
		want  int
	}{
		{0, 50, 0},
		{50, 50, 0},
		{51, 50, 50},
		{120, 50, 100},
		{10000, 50, 9950},
		{20000, 50, 9950},
		{10001, 30, 9970},
		{5, 0, 0},
	}
	for _, tt := range tests {
		if got := lastPageFrom(tt.total, tt.size); got != tt.want {
			t.Errorf("lastPageFrom(%d, %d) = %d, want %d", tt.total, tt.size, got, tt.want)
		}
	}
}

func TestDocumentsPageJump(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		from      int
		total     int64
		docs      int
		startIdx  int
		wantFrom  int
		wantLoad  bool
		loaded    int
		loadTotal int64
		wantIdx   int
	}{
		{name: "G single page", key: "G", total: 3, docs: 3, wantIdx: 2},
		{name: "end single page", key: "end", total: 3, docs: 3, wantIdx: 2},
		{name: "G multi page", key: "G", total: 120, docs: 50, wantFrom: 100, wantLoad: true, loaded: 20, loadTotal: 120, wantIdx: 19},
		{name: "G on last page", key: "G", from: 100, total: 120, docs: 20, wantFrom: 100, wantIdx: 19},
		{name: "G capped at window", key: "G", total: 20000, docs: 50, wantFrom: 9950, wantLoad: true, loaded: 50, loadTotal: 20000, wantIdx: 49},
		{name: "G overshoot snaps and lands", key: "G", total: 120, docs: 50, wantFrom: 50, wantLoad: true, loaded: 0, loadTotal: 60, wantIdx: 9},
		{name: "g from later page", key: "g", from: 100, total: 120, docs: 20, startIdx: 5, wantLoad: true, loaded: 50, loadTotal: 120, wantIdx: 0},
		{name: "home on first page", key: "home", total: 120, docs: 50, startIdx: 7, wantIdx: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.PageSize = 50
			m.DocFrom = tt.from
			m.DocTotal = tt.total
			m.Documents = makeDocs(tt.docs)
			m.SelectedDocIdx = tt.startIdx
			nm, cmd := m.handleDocumentsKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if (cmd != nil) != tt.wantLoad {
				t.Fatalf("load = %v, want %v", cmd != nil, tt.wantLoad)
			}
			if tt.wantLoad {
				nm, cmd = m.Update(types.DocumentsLoadedMsg{Documents: makeDocs(tt.loaded), Total: tt.loadTotal})
				m = nm.(Model)
				if cmd != nil {
					nm, _ = m.Update(types.DocumentsLoadedMsg{Documents: makeDocs(10), Total: tt.loadTotal})
					m = nm.(Model)
				}
			}
			if m.DocFrom != tt.wantFrom || m.SelectedDocIdx != tt.wantIdx || m.DocLandLast {
				t.Fatalf("from=%d idx=%d land=%v, want from=%d idx=%d", m.DocFrom, m.SelectedDocIdx, m.DocLandLast, tt.wantFrom, tt.wantIdx)
			}
		})
	}
}

func TestDocumentsPageJumpCancelledByOtherKey(t *testing.T) {
	m, _ := testModel(t)
	m.Screen = types.ScreenDocuments
	m.CurrentIndex = &types.IndexInfo{Name: "products"}
	m.DocTotal = 120
	m.Documents = makeDocs(50)
	nm, _ := m.handleDocumentsKeys("G", makeKey("G"))
	m = nm.(Model)
	if !m.DocLandLast {
		t.Fatal("pending land not set")
	}
	nm, _ = m.handleDocumentsKeys("j", makeKey("j"))
	m = nm.(Model)
	nm, _ = m.Update(types.DocumentsLoadedMsg{Documents: makeDocs(20), Total: 120})
	m = nm.(Model)
	if m.SelectedDocIdx != 0 || m.DocLandLast {
		t.Fatalf("idx=%d land=%v", m.SelectedDocIdx, m.DocLandLast)
	}
}

func TestSearchPageJump(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		from     int
		total    int64
		hits     int
		startIdx int
		wantFrom int
		wantLoad bool
		loaded   int
		wantIdx  int
	}{
		{name: "G single page", key: "G", total: 3, hits: 3, wantIdx: 2},
		{name: "G multi page", key: "G", total: 120, hits: 50, wantFrom: 100, wantLoad: true, loaded: 20, wantIdx: 19},
		{name: "end on last page", key: "end", from: 100, total: 120, hits: 20, wantFrom: 100, wantIdx: 19},
		{name: "G capped at window", key: "G", total: 50000, hits: 50, wantFrom: 9950, wantLoad: true, loaded: 50, wantIdx: 49},
		{name: "g from later page", key: "g", from: 100, total: 120, hits: 20, startIdx: 4, wantLoad: true, loaded: 50, wantIdx: 0},
		{name: "home on first page", key: "home", total: 120, hits: 50, startIdx: 6, wantIdx: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenSearch
			m.SearchFocus = "results"
			m.PageSize = 50
			m.SearchFrom = tt.from
			m.SearchResult = &types.SearchResult{Total: tt.total, Hits: makeDocs(tt.hits)}
			m.SelectedDocIdx = tt.startIdx
			nm, cmd := m.handleSearchKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if (cmd != nil) != tt.wantLoad {
				t.Fatalf("load = %v, want %v", cmd != nil, tt.wantLoad)
			}
			if tt.wantLoad {
				nm, _ = m.Update(types.SearchResultMsg{Result: types.SearchResult{Total: tt.total, Hits: makeDocs(tt.loaded)}})
				m = nm.(Model)
			}
			if m.SearchFrom != tt.wantFrom || m.SelectedDocIdx != tt.wantIdx || m.SearchLandLast {
				t.Fatalf("from=%d idx=%d land=%v, want from=%d idx=%d", m.SearchFrom, m.SelectedDocIdx, m.SearchLandLast, tt.wantFrom, tt.wantIdx)
			}
		})
	}
}

func TestQueryPage(t *testing.T) {
	tests := []struct {
		query    string
		wantSize int
		wantFrom int
	}{
		{"", 50, -1},
		{"status:ok", 50, -1},
		{`{"size":10}`, 10, -1},
		{`{"from":0}`, 50, 0},
		{`{"from":20,"size":10}`, 10, 20},
		{`{"size":0}`, 50, -1},
		{`{bad`, 50, -1},
	}
	for _, tt := range tests {
		size, from := queryPage(tt.query, 50)
		if size != tt.wantSize || from != tt.wantFrom {
			t.Errorf("queryPage(%q) = %d, %d, want %d, %d", tt.query, size, from, tt.wantSize, tt.wantFrom)
		}
	}
}

func TestWithoutFrom(t *testing.T) {
	tests := []struct {
		query string
		want  string
	}{
		{"", ""},
		{"status:ok", "status:ok"},
		{`{"size":10}`, `{"size":10}`},
		{`{"from":20,"size":10}`, `{"size":10}`},
		{`{"query":{"match":{"from":1}},"from":0}`, `{"query":{"match":{"from":1}}}`},
	}
	for _, tt := range tests {
		if got := withoutFrom(tt.query); got != tt.want {
			t.Errorf("withoutFrom(%q) = %q, want %q", tt.query, got, tt.want)
		}
	}
}

func TestPageJumpJSONPagination(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		query    string
		from     int
		wantFrom int
		wantLoad bool
		wantQ    string
	}{
		{name: "G json size", key: "G", query: `{"size":10}`, wantFrom: 110, wantLoad: true, wantQ: `{"size":10}`},
		{name: "G json from", key: "G", query: `{"from":0}`, wantFrom: 100, wantLoad: true, wantQ: `{}`},
		{name: "G json from on last page", key: "G", query: `{"from":0,"size":10}`, from: 110, wantFrom: 110, wantLoad: true, wantQ: `{"size":10}`},
		{name: "G json from at last page", key: "G", query: `{"from":110,"size":10}`, from: 110, wantFrom: 110},
		{name: "g json from later page", key: "g", query: `{"from":0}`, from: 100, wantLoad: true, wantQ: `{}`},
		{name: "g json nonzero from", key: "g", query: `{"from":20}`, wantLoad: true, wantQ: `{}`},
		{name: "g json from on first page", key: "g", query: `{"from":0}`},
	}
	for _, tt := range tests {
		t.Run("documents "+tt.name, func(t *testing.T) {
			m, mock := testModel(t)
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.DocQuery = tt.query
			m.DocFrom = tt.from
			m.DocTotal = 120
			m.Documents = makeDocs(10)
			nm, cmd := m.handleDocumentsKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if (cmd != nil) != tt.wantLoad || m.DocFrom != tt.wantFrom {
				t.Fatalf("load=%v from=%d, want load=%v from=%d", cmd != nil, m.DocFrom, tt.wantLoad, tt.wantFrom)
			}
			if cmd != nil {
				cmd()
				if mock.LastSearchQ != tt.wantQ || m.DocQuery != tt.query {
					t.Fatalf("sent %q shown %q, want sent %q shown %q", mock.LastSearchQ, m.DocQuery, tt.wantQ, tt.query)
				}
			}
		})
		t.Run("search "+tt.name, func(t *testing.T) {
			m, mock := testModel(t)
			m.Screen = types.ScreenSearch
			m.SearchFocus = "results"
			m.SearchQuery = tt.query
			m.SearchArea = nil
			m.SearchFrom = tt.from
			m.SearchResult = &types.SearchResult{Total: 120, Hits: makeDocs(10)}
			nm, cmd := m.handleSearchKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if (cmd != nil) != tt.wantLoad || m.SearchFrom != tt.wantFrom {
				t.Fatalf("load=%v from=%d, want load=%v from=%d", cmd != nil, m.SearchFrom, tt.wantLoad, tt.wantFrom)
			}
			if cmd != nil {
				cmd()
				if mock.LastSearchQ != tt.wantQ || m.searchQueryValue() != tt.query {
					t.Fatalf("sent %q shown %q, want sent %q shown %q", mock.LastSearchQ, m.searchQueryValue(), tt.wantQ, tt.query)
				}
			}
		})
	}
}

func TestPageJumpWhileOtherLoad(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "G", key: "G"},
		{name: "end", key: "end"},
	}
	for _, tt := range tests {
		t.Run("documents "+tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.DocFrom = 100
			m.DocTotal = 120
			m.Documents = makeDocs(20)
			m.Loading = true
			nm, cmd := m.handleDocumentsKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if cmd != nil || m.SelectedDocIdx != 19 || m.DocLandLast {
				t.Fatalf("load=%v idx=%d land=%v, want idx 19", cmd != nil, m.SelectedDocIdx, m.DocLandLast)
			}
		})
		t.Run("search "+tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenSearch
			m.SearchFocus = "results"
			m.SearchFrom = 100
			m.SearchResult = &types.SearchResult{Total: 120, Hits: makeDocs(20)}
			nm, _ := m.handleSearchKeys("#", makeKey("#"))
			m = nm.(Model)
			nm, cmd := m.handleSearchKeys(tt.key, makeKey(tt.key))
			m = nm.(Model)
			if cmd != nil || m.SelectedDocIdx != 19 || m.SearchLandLast {
				t.Fatalf("load=%v idx=%d land=%v, want idx 19", cmd != nil, m.SelectedDocIdx, m.SearchLandLast)
			}
		})
	}
}

func TestPageJumpRepeatKeepsLanding(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{name: "G twice", keys: []string{"G", "G"}},
		{name: "G then end", keys: []string{"G", "end"}},
	}
	for _, tt := range tests {
		t.Run("documents "+tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.DocTotal = 120
			m.Documents = makeDocs(50)
			for _, k := range tt.keys {
				nm, _ := m.handleDocumentsKeys(k, makeKey(k))
				m = nm.(Model)
			}
			nm, _ := m.Update(types.DocumentsLoadedMsg{Documents: makeDocs(20), Total: 120})
			m = nm.(Model)
			if m.DocFrom != 100 || m.SelectedDocIdx != 19 {
				t.Fatalf("from=%d idx=%d, want 100/19", m.DocFrom, m.SelectedDocIdx)
			}
		})
		t.Run("search "+tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenSearch
			m.SearchFocus = "results"
			m.SearchResult = &types.SearchResult{Total: 120, Hits: makeDocs(50)}
			for _, k := range tt.keys {
				nm, _ := m.handleSearchKeys(k, makeKey(k))
				m = nm.(Model)
			}
			nm, _ := m.Update(types.SearchResultMsg{Result: types.SearchResult{Total: 120, Hits: makeDocs(20)}})
			m = nm.(Model)
			if m.SearchFrom != 100 || m.SelectedDocIdx != 19 {
				t.Fatalf("from=%d idx=%d, want 100/19", m.SearchFrom, m.SelectedDocIdx)
			}
		})
	}
}

func TestSearchPageJumpOvershoot(t *testing.T) {
	tests := []struct {
		name     string
		land     bool
		wantFrom int
		wantLoad bool
		wantIdx  int
	}{
		{name: "jump snaps and lands", land: true, wantFrom: 50, wantLoad: true, wantIdx: 9},
		{name: "plain page left alone", wantFrom: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := testModel(t)
			m.Screen = types.ScreenSearch
			m.SearchFrom = 100
			m.SearchLandLast = tt.land
			m.Loading = true
			nm, cmd := m.Update(types.SearchResultMsg{Result: types.SearchResult{Total: 60}})
			m = nm.(Model)
			if (cmd != nil) != tt.wantLoad || m.SearchFrom != tt.wantFrom {
				t.Fatalf("load=%v from=%d, want load=%v from=%d", cmd != nil, m.SearchFrom, tt.wantLoad, tt.wantFrom)
			}
			if tt.wantLoad {
				nm, _ = m.Update(types.SearchResultMsg{Result: types.SearchResult{Total: 60, Hits: makeDocs(10)}})
				m = nm.(Model)
			}
			if m.SelectedDocIdx != tt.wantIdx || m.SearchLandLast {
				t.Fatalf("idx=%d land=%v, want idx=%d", m.SelectedDocIdx, m.SearchLandLast, tt.wantIdx)
			}
		})
	}
}

func TestPagingSendsShownOffset(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		total    int64
		keys     []string
		wantFrom int
	}{
		{name: "refresh after G with json from", query: `{"from":0}`, total: 120, keys: []string{"G", "r"}, wantFrom: 100},
		{name: "next after explicit from", query: `{"from":100,"size":50}`, total: 300, keys: []string{"n"}, wantFrom: 150},
		{name: "initial explicit from", query: `{"from":100,"size":50}`, total: 300, wantFrom: 100},
		{name: "refresh on later page", query: `{"size":50}`, total: 300, keys: []string{"n", "n", "r"}, wantFrom: 100},
		{name: "refresh on later page with json from", query: `{"from":0}`, total: 300, keys: []string{"n", "r"}, wantFrom: 50},
	}
	check := func(t *testing.T, got int, mock *testutil.MockES, want int) {
		t.Helper()
		if _, f := queryPage(mock.LastSearchQ, 0); f >= 0 {
			t.Fatalf("sent query %q still carries from", mock.LastSearchQ)
		}
		if got != want || mock.LastSearchFrom != want {
			t.Fatalf("shown from=%d sent from=%d, want %d", got, mock.LastSearchFrom, want)
		}
	}
	for _, tt := range tests {
		t.Run("documents "+tt.name, func(t *testing.T) {
			m, mock := testModel(t)
			mock.SearchResult = types.SearchResult{Total: tt.total, Hits: makeDocs(50)}
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.PageSize = 50
			m.Inputs.SearchInput.SetValue(tt.query)
			m.Inputs.SearchInput.Focus()
			for _, key := range append([]string{"enter"}, tt.keys...) {
				nm, cmd := m.handleDocumentsKeys(key, makeKey(key))
				m = nm.(Model)
				if cmd == nil {
					t.Fatalf("%s: no request", key)
				}
				nm, _ = m.Update(cmd())
				m = nm.(Model)
			}
			check(t, m.DocFrom, mock, tt.wantFrom)
		})
		t.Run("search "+tt.name, func(t *testing.T) {
			m, mock := testModel(t)
			mock.SearchResult = types.SearchResult{Total: tt.total, Hits: makeDocs(50)}
			m.Screen = types.ScreenSearch
			m.PageSize = 50
			m.SearchQuery = tt.query
			nm, cmd := m.runSearchQuery()
			m = nm.(Model)
			for _, key := range tt.keys {
				nm, _ = m.Update(cmd())
				m = nm.(Model)
				nm, cmd = m.handleSearchKeys(key, makeKey(key))
				m = nm.(Model)
				if cmd == nil {
					t.Fatalf("%s: no request", key)
				}
			}
			nm, _ = m.Update(cmd())
			m = nm.(Model)
			check(t, m.SearchFrom, mock, tt.wantFrom)
		})
	}
}

func TestDocumentReloadKeepsShownOffset(t *testing.T) {
	tests := []struct {
		name     string
		msg      any
		wantFrom int
	}{
		{name: "saved", msg: types.DocumentSavedMsg{Index: "products", ID: "1"}, wantFrom: 100},
		{name: "deleted", msg: types.DocumentDeletedMsg{Index: "products", ID: "1"}, wantFrom: 100},
		{name: "bulk deleted", msg: types.BulkDeleteMsg{Index: "products"}, wantFrom: 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, mock := testModel(t)
			m.Screen = types.ScreenDocuments
			m.CurrentIndex = &types.IndexInfo{Name: "products"}
			m.DocQuery = `{"from":20}`
			m.DocFrom = 100
			nm, cmd := m.Update(tt.msg)
			m = nm.(Model)
			if cmd == nil {
				t.Fatal("no reload")
			}
			cmd()
			if m.DocFrom != tt.wantFrom || mock.LastSearchFrom != tt.wantFrom || mock.LastSearchQ != `{}` {
				t.Fatalf("shown from=%d sent from=%d q=%q, want %d {}", m.DocFrom, mock.LastSearchFrom, mock.LastSearchQ, tt.wantFrom)
			}
		})
	}
}
