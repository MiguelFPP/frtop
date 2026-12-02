package chart

import (
	"strings"
	"testing"
)

func TestSparklineShape(t *testing.T) {
	t.Parallel()

	line := Sparkline([]float64{0, 25, 50, 75, 100}, 8, 100)
	if len([]rune(line)) != 8 {
		t.Fatalf("Sparkline() has %d cells, want 8: %q", len([]rune(line)), line)
	}
	if !strings.HasPrefix(line, "▁") {
		t.Errorf("Sparkline() must start at the oldest sample: %q", line)
	}
	if !strings.HasSuffix(line, "█") {
		t.Errorf("Sparkline() must end with the maximum glyph: %q", line)
	}
}

func TestSparklineResamples(t *testing.T) {
	t.Parallel()

	if got, want := Sparkline([]float64{50}, 4, 100), "▅▅▅▅"; got != want {
		t.Errorf("a single sample = %q, want %q", got, want)
	}
	if got, want := Sparkline([]float64{0, 100}, 3, 100), "▁▅█"; got != want {
		t.Errorf("an interpolated ramp = %q, want %q", got, want)
	}
}

func TestAreaShape(t *testing.T) {
	t.Parallel()

	rows := Area([]float64{0, 50, 100}, 4, 2, 100)
	if len(rows) != 2 {
		t.Fatalf("Area() = %d rows, want 2", len(rows))
	}
	for index, row := range rows {
		if got := len([]rune(row)); got != 4 {
			t.Errorf("row %d has %d cells, want 4: %q", index, got, row)
		}
	}

	full := Area([]float64{100}, 1, 1, 100)
	if got, want := full[0], "⣿"; got != want {
		t.Errorf("a saturated sample = %q, want %q", got, want)
	}

	empty := Area(nil, 3, 1, 100)
	if got, want := empty[0], "   "; got != want {
		t.Errorf("an empty history = %q, want %q", got, want)
	}
}

func TestStackAddsUpToTheWidth(t *testing.T) {
	t.Parallel()

	bar := Stack([]float64{50, 25, 25}, 10)
	if got, want := len(bar.Parts), 3; got != want {
		t.Fatalf("Stack() = %d parts, want %d", got, want)
	}

	total := len([]rune(bar.Empty))
	for index, part := range bar.Parts {
		total += len([]rune(part))
		if strings.ContainsRune(part, barEmpty) {
			t.Errorf("part %d must only contain the filled glyph: %q", index, part)
		}
	}
	if total != 10 {
		t.Errorf("the bar adds up to %d cells, want 10", total)
	}
}

func TestStackWithoutValues(t *testing.T) {
	t.Parallel()

	bar := Stack(nil, 4)
	if got, want := bar.Empty, "░░░░"; got != want {
		t.Errorf("Empty = %q, want %q", got, want)
	}
}
