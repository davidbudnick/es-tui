package ui

import (
	"fmt"
	"testing"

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
