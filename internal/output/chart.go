package output

import "strings"

const (
	barFull  = "\u2593"
	barEmpty = "\u2591"
)

// RenderBar creates a progress bar string of the given width.
// fraction should be between 0 and 1.
// Exported so TUI package can reuse it.
func RenderBar(fraction float64, width int) string {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}

	filled := int(fraction * float64(width))
	empty := width - filled

	return strings.Repeat(barFull, filled) + strings.Repeat(barEmpty, empty)
}
