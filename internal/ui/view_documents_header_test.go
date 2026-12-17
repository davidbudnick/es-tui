package ui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/davidbudnick/es-tui/internal/types"
)

var headerANSI = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// TestDocumentDetailHeader checks the redis-tui style header lines.
func TestDocumentDetailHeader(t *testing.T) {
	tests := []struct {
		name  string
		doc   types.Document
		want  []string
		avoid []string
	}{
		{
			name:  "id only",
			doc:   types.Document{Index: "logs", ID: "7"},
			want:  []string{"Document Detail", "  Index: logs", "     ID: 7", "Value:"},
			avoid: []string{"Summary:", "Score:"},
		},
		{
			name:  "summary",
			doc:   types.Document{Index: "logs", ID: "7", Score: 1, Source: map[string]any{"message": "hello"}},
			want:  []string{"     ID: 7", "Summary: hello"},
			avoid: []string{"Score:"},
		},
		{
			name: "score beside id",
			doc:  types.Document{Index: "logs", ID: "7", Score: 2.5, Source: map[string]any{"message": "hello"}},
			want: []string{"     ID: 7  Score: 2.5000", "Summary: hello"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := headerANSI.ReplaceAllString(documentDetailHeader(tt.doc, 80), "")
			lines := strings.Split(out, "\n")
			for _, l := range lines {
				if l != "" && len([]rune(l)) != 80 {
					t.Errorf("line not centered to width 80: %q", l)
				}
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, a := range tt.avoid {
				if strings.Contains(out, a) {
					t.Errorf("unexpected %q in:\n%s", a, out)
				}
			}
			if lines[len(lines)-2] != strings.Repeat(" ", 37)+"Value:"+strings.Repeat(" ", 37) {
				t.Errorf("Value label not centered: %q", lines[len(lines)-2])
			}
		})
	}
}
