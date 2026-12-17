package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/davidbudnick/es-tui/internal/types"
)

// documentDetailHeader renders the redis-tui style title, metadata lines, and Value label.
func documentDetailHeader(doc types.Document, boxWidth int) string {
	center := func(s string) string {
		return lipgloss.PlaceHorizontal(boxWidth, lipgloss.Center, s)
	}
	var b strings.Builder
	b.WriteString(center(titleStyle.Render("Document Detail")))
	b.WriteString("\n\n")
	b.WriteString(center(keyStyle.Render("  Index: ") + normalStyle.Render(doc.Index)))
	b.WriteString("\n")
	idLine := keyStyle.Render("     ID: ") + normalStyle.Render(doc.ID)
	if doc.Score > 0.001 && (doc.Score < 0.999 || doc.Score > 1.001) {
		idLine += "  " + keyStyle.Render("Score: ") + normalStyle.Render(fmt.Sprintf("%.4f", doc.Score))
	}
	b.WriteString(center(idLine))
	if s := docSummary(doc); s != "" && s != doc.ID {
		b.WriteString("\n")
		b.WriteString(center(keyStyle.Render("Summary: ") + normalStyle.Render(truncate(s, min(boxWidth-11, 60)))))
	}
	b.WriteString("\n\n")
	b.WriteString(center(keyStyle.Render("Value:")))
	b.WriteString("\n")
	return b.String()
}
