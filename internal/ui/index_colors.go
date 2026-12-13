package ui

import (
	"hash/fnv"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// segmentPalette is the rainbow of 256-color codes index name segments take.
var segmentPalette = []string{"203", "208", "220", "113", "44", "75", "141", "207"}

// idColor is the one palette color every id segment shares.
var idColor = segmentPalette[1]

// nameColors are the palette colors left for named segments, hashed by segment text.
var nameColors = slices.Delete(slices.Clone(segmentPalette), 1, 2)

// indexSegmentRe matches one index name segment, keeping a whole UUID that ends at a separator or the end as a single segment in group 1.
var indexSegmentRe = regexp.MustCompile(`([0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12})(?:[-._]|$)|[^-._]+`)

// uuidRe matches a full UUID.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// hexIDRe matches a hex string of eight or more characters.
var hexIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8,}$`)

// isIDSegment reports whether seg reads as an id: digits, a UUID, or a long hex string with a digit.
func isIDSegment(seg string) bool {
	if seg == "" {
		return false
	}
	if strings.Trim(seg, "0123456789") == "" || uuidRe.MatchString(seg) {
		return true
	}
	return hexIDRe.MatchString(seg) && strings.ContainsAny(seg, "0123456789")
}

// segmentColor returns the shared id color for id segments and a palette color hashed from the text for names.
func segmentColor(seg string) string {
	if isIDSegment(seg) {
		return idColor
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(seg))
	return nameColors[h.Sum64()%uint64(len(nameColors))]
}

// paintIndex colors each segment of cut, a prefix of name, by its full name segment, or underlines it when selected.
func paintIndex(name, cut string, selected bool) string {
	if selected {
		return selectedStyle.Underline(true).Render(cut)
	}
	var b strings.Builder
	pos := 0
	for _, m := range indexSegmentRe.FindAllStringSubmatchIndex(name, -1) {
		span := m[:2]
		if m[2] >= 0 {
			span = m[2:4]
		}
		if span[0] >= len(cut) {
			break
		}
		if span[0] > pos {
			b.WriteString(normalStyle.Render(cut[pos:span[0]]))
		}
		end := min(span[1], len(cut))
		b.WriteString(normalStyle.Foreground(lipgloss.Color(segmentColor(name[span[0]:span[1]]))).Render(cut[span[0]:end]))
		pos = end
	}
	if pos < len(cut) {
		b.WriteString(normalStyle.Render(cut[pos:]))
	}
	return b.String()
}

// indexNameCell renders name truncated and padded to width runes with each segment colored.
func indexNameCell(name string, width int, selected bool) string {
	cut, ell := truncate(name, width), ""
	if len(name) > width && width > 3 {
		cut, ell = name[:width-3], "..."
	}
	pad := strings.Repeat(" ", max(width-utf8.RuneCountInString(cut+ell), 0))
	cell := paintIndex(name, cut, selected)
	if selected {
		return cell + selectedStyle.Render(ell+pad)
	}
	if ell != "" {
		cell += normalStyle.Render(ell)
	}
	return cell + pad
}
