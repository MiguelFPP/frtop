package chart

import (
	"reflect"
	"testing"
)

func TestHistoryKeepsTheNewestSamples(t *testing.T) {
	t.Parallel()

	h := NewHistory(3)
	for _, value := range []float64{1, 2, 3, 4, 5} {
		h.Push(value)
	}

	if got, want := h.Len(), 3; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	if got, want := h.Capacity(), 3; got != want {
		t.Errorf("Capacity() = %d, want %d", got, want)
	}
	if got, want := h.Values(), []float64{3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Errorf("Values() = %v, want %v", got, want)
	}
	if got, ok := h.Last(); !ok || got != 5 {
		t.Errorf("Last() = %v, %v, want 5, true", got, ok)
	}
}

func TestHistoryBeforeItIsFull(t *testing.T) {
	t.Parallel()

	h := NewHistory(4)
	h.Push(10)
	h.Push(20)

	if got, want := h.Values(), []float64{10, 20}; !reflect.DeepEqual(got, want) {
		t.Errorf("Values() = %v, want %v", got, want)
	}
}

func TestEmptyHistory(t *testing.T) {
	t.Parallel()

	var zero History
	zero.Push(1)

	if zero.Len() != 0 || len(zero.Values()) != 0 {
		t.Errorf("an unusable zero history must stay empty: %+v", zero)
	}
	if _, ok := zero.Last(); ok {
		t.Error("Last() of an empty history must be false")
	}
}
