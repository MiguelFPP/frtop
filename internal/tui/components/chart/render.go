package chart

import (
	"math"
	"strings"
)

const (
	barFilled = '█'
	barEmpty  = '░'
)

var sparkRunes = []rune("▁▂▃▄▅▆▇█")

// Braille dot bits by vertical sub-row, for the left and right dot columns.
var (
	brailleLeft  = [4]int{0x01, 0x02, 0x04, 0x40}
	brailleRight = [4]int{0x08, 0x10, 0x20, 0x80}
)

// Sparkline renders the history as one row of block glyphs. The samples are
// resampled to width cells and clamped to [0, maxValue].
func Sparkline(values []float64, width int, maxValue float64) string {
	if width <= 0 {
		return ""
	}

	points := resample(values, width)
	if len(points) == 0 {
		return strings.Repeat(" ", width)
	}

	var b strings.Builder
	b.Grow(width)
	for _, value := range points {
		b.WriteRune(sparkRune(value, maxValue))
	}

	return b.String()
}

func sparkRune(value, maxValue float64) rune {
	ratio := normalized(value, maxValue)
	index := int(math.Round(ratio * float64(len(sparkRunes)-1)))

	return sparkRunes[index]
}

// Area renders the last width*2 samples as a filled braille chart exactly
// height rows high and width cells wide. Values are clamped to [0, maxValue].
func Area(values []float64, width, height int, maxValue float64) []string {
	if width <= 0 || height <= 0 {
		return nil
	}

	rows := make([]string, height)
	if len(values) == 0 {
		for index := range rows {
			rows[index] = strings.Repeat(" ", width)
		}

		return rows
	}

	dots := width * 2
	points := resample(values, dots)

	maxLevel := height*4 - 1
	levels := make([]int, dots)
	for index, value := range points {
		ratio := normalized(value, maxValue)
		levels[index] = int(math.Round((1 - ratio) * float64(maxLevel)))
		if levels[index] > maxLevel {
			levels[index] = maxLevel
		}
	}

	for row := 0; row < height; row++ {
		var b strings.Builder
		b.Grow(width)

		for cell := 0; cell < width; cell++ {
			bits := 0
			for sub := 0; sub < 4; sub++ {
				y := row*4 + sub
				if y >= levels[cell*2] {
					bits |= brailleLeft[sub]
				}
				if y >= levels[cell*2+1] {
					bits |= brailleRight[sub]
				}
			}

			if bits == 0 {
				b.WriteRune(' ')

				continue
			}

			b.WriteRune(rune(0x2800 + bits))
		}

		rows[row] = b.String()
	}

	return rows
}

// Bar is a stacked bar split into styled runs: one Part per input value and the
// Empty run that fills the remaining cells.
type Bar struct {
	Parts []string
	Empty string
}

// Stack distributes width cells proportionally to values. The last value takes
// the rounding remainder, so the parts plus Empty always add up to width.
func Stack(values []float64, width int) Bar {
	if width <= 0 {
		return Bar{}
	}

	total := 0.0
	for _, value := range values {
		if value > 0 {
			total += value
		}
	}
	if total <= 0 || len(values) == 0 {
		return Bar{Empty: strings.Repeat(string(barEmpty), width)}
	}

	parts := make([]string, len(values))
	used := 0

	for index, value := range values {
		cells := width - used
		if index < len(values)-1 {
			cells = 0
			if value > 0 {
				cells = int(value / total * float64(width))
			}
			if cells > width-used {
				cells = width - used
			}
		}
		if cells < 0 {
			cells = 0
		}

		parts[index] = strings.Repeat(string(barFilled), cells)
		used += cells
	}

	return Bar{Parts: parts, Empty: strings.Repeat(string(barEmpty), width-used)}
}

// resample maps values onto count points with linear interpolation. It keeps a
// short history filling the whole width and compresses a long one.
func resample(values []float64, count int) []float64 {
	if count <= 0 || len(values) == 0 {
		return nil
	}
	if len(values) == 1 {
		out := make([]float64, count)
		for index := range out {
			out[index] = values[0]
		}

		return out
	}

	out := make([]float64, count)
	last := len(values) - 1
	for index := 0; index < count; index++ {
		position := 0.0
		if count > 1 {
			position = float64(index) * float64(last) / float64(count-1)
		}

		left := int(math.Floor(position))
		if left >= last {
			out[index] = values[last]

			continue
		}

		fraction := position - float64(left)
		out[index] = values[left]*(1-fraction) + values[left+1]*fraction
	}

	return out
}

func normalized(value, maxValue float64) float64 {
	if maxValue <= 0 {
		maxValue = 1
	}

	ratio := value / maxValue
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}

	return ratio
}
