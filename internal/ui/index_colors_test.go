package ui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestIsIDSegment(t *testing.T) {
	tests := []struct {
		seg  string
		want bool
	}{
		{"", false},
		{"2026", true},
		{"12", true},
		{"000001", true},
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"a1b2c3d4", true},
		{"deadbeef", false},
		{"a1b2c3", false},
		{"logs", false},
		{"kibana", false},
		{"v2", false},
	}
	for _, tt := range tests {
		t.Run(tt.seg, func(t *testing.T) {
			if got := isIDSegment(tt.seg); got != tt.want {
				t.Errorf("isIDSegment(%q) = %v, want %v", tt.seg, got, tt.want)
			}
		})
	}
}

func TestSegmentColor(t *testing.T) {
	tests := []struct {
		seg  string
		isID bool
	}{
		{"logs", false},
		{"kibana", false},
		{"ds", false},
		{"orders", false},
		{"2026", true},
		{"000001", true},
		{"a1b2c3d4e5", true},
	}
	for _, tt := range tests {
		t.Run(tt.seg, func(t *testing.T) {
			c := segmentColor(tt.seg)
			if c != segmentColor(tt.seg) {
				t.Errorf("segmentColor(%q) not deterministic", tt.seg)
			}
			if tt.isID && c != "208" {
				t.Errorf("segmentColor(%q) = %s, want 208", tt.seg, c)
			}
			if !tt.isID && (c == "208" || !slices.Contains(nameColors, c)) {
				t.Errorf("segmentColor(%q) = %s, want a name color", tt.seg, c)
			}
		})
	}
}

func TestPaintIndex(t *testing.T) {
	tests := []struct {
		name     string
		cut      string
		selected bool
		want     string
	}{
		{"logs-2026.12.10", "logs-2026.12.10", false, segColored("logs") + normalStyle.Render("-") + segColored("2026") + normalStyle.Render(".") + segColored("12") + normalStyle.Render(".") + segColored("10")},
		{".kibana_1", ".kibana_1", false, normalStyle.Render(".") + segColored("kibana") + normalStyle.Render("_") + segColored("1")},
		{"orders-archive", "orders-arc", false, segColored("orders") + normalStyle.Render("-") + normalStyle.Foreground(lipgloss.Color(segmentColor("archive"))).Render("arc")},
		{"logs-", "logs-", false, segColored("logs") + normalStyle.Render("-")},
		{"logs-550e8400-e29b-41d4-a716-446655440000", "logs-550e8400-e29b-41d4-a716-446655440000", false, segColored("logs") + normalStyle.Render("-") + segColored("550e8400-e29b-41d4-a716-446655440000")},
		{"logs-550e8400-e29b-41d4-a716-446655440000.1", "logs-550e8400-e29b-41d4-a716-446655440000.1", false, segColored("logs") + normalStyle.Render("-") + segColored("550e8400-e29b-41d4-a716-446655440000") + normalStyle.Render(".") + segColored("1")},
		{"logs-550e8400-e29b-41d4-a716-446655440000archive", "logs-550e8400-e29b-41d4-a716-446655440000archive", false, segColored("logs") + normalStyle.Render("-") + segColored("550e8400") + normalStyle.Render("-") + segColored("e29b") + normalStyle.Render("-") + segColored("41d4") + normalStyle.Render("-") + segColored("a716") + normalStyle.Render("-") + segColored("446655440000archive")},
		{"logs-2026", "logs-2026", true, selectedStyle.Underline(true).Render("logs-2026")},
	}
	for _, tt := range tests {
		t.Run(tt.cut, func(t *testing.T) {
			if got := paintIndex(tt.name, tt.cut, tt.selected); got != tt.want {
				t.Errorf("paintIndex(%q, %q, %v) = %q, want %q", tt.name, tt.cut, tt.selected, got, tt.want)
			}
		})
	}
}

func TestIndexNameCell(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		selected bool
		text     string
	}{
		{"logs-2026", 20, false, "logs-2026"},
		{"logs-2026", 20, true, "logs-2026"},
		{".ds-logs-app-2026.12.10-000001", 16, false, ".ds-logs-app-..."},
		{".ds-logs-app-2026.12.10-000001", 16, true, ".ds-logs-app-..."},
		{"orders", 3, false, "ord"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := indexNameCell(tt.name, tt.width, tt.selected)
			if w := lipgloss.Width(got); w != tt.width {
				t.Errorf("width = %d, want %d", w, tt.width)
			}
			if plain := strings.TrimRight(stripStyles(got), " "); plain != tt.text {
				t.Errorf("text = %q, want %q", plain, tt.text)
			}
		})
	}
}

// segColored renders seg in its segment color.
func segColored(seg string) string {
	return normalStyle.Foreground(lipgloss.Color(segmentColor(seg))).Render(seg)
}

// stripStyles removes ANSI escape sequences from s.
func stripStyles(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
