// Package chart renders the sparklines and history graphs of the system views.
package chart

// History is a fixed-capacity ring of samples, oldest first. The zero value is
// unusable: build it with NewHistory. It is not safe for concurrent use.
type History struct {
	values []float64
	next   int
	count  int
}

// NewHistory returns a history that keeps the last capacity samples.
func NewHistory(capacity int) History {
	if capacity < 0 {
		capacity = 0
	}

	return History{values: make([]float64, capacity)}
}

// Push appends one sample, dropping the oldest when the ring is full.
func (h *History) Push(value float64) {
	if len(h.values) == 0 {
		return
	}

	h.values[h.next] = value
	h.next = (h.next + 1) % len(h.values)
	if h.count < len(h.values) {
		h.count++
	}
}

// Len returns how many samples the ring holds.
func (h History) Len() int {
	return h.count
}

// Capacity returns how many samples the ring can keep.
func (h History) Capacity() int {
	return len(h.values)
}

// Values returns a fresh slice with the samples from oldest to newest.
func (h History) Values() []float64 {
	out := make([]float64, 0, h.count)
	if h.count == 0 {
		return out
	}

	start := h.next - h.count
	if start < 0 {
		start += len(h.values)
	}

	for index := 0; index < h.count; index++ {
		out = append(out, h.values[(start+index)%len(h.values)])
	}

	return out
}

// Last returns the newest sample.
func (h History) Last() (float64, bool) {
	if h.count == 0 {
		return 0, false
	}

	index := h.next - 1
	if index < 0 {
		index += len(h.values)
	}

	return h.values[index], true
}
