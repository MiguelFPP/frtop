package procfs

import (
	"fmt"

	"github.com/MiguelFPP/frtop/internal/domain"
)

// Options configures the adapter at construction time.
type Options struct {
	// GroupBy selects how SystemSnapshot groups the processes. The zero value
	// keeps the executable as the primary key.
	GroupBy domain.GroupStrategy
}

// resolveOptions validates the options and applies the defaults.
func resolveOptions(opts Options) (Options, error) {
	if opts.GroupBy == "" {
		opts.GroupBy = domain.DefaultGroupStrategy
	}

	strategy, ok := domain.GroupStrategyOf(string(opts.GroupBy))
	if !ok {
		return Options{}, fmt.Errorf("%w: estrategia de agrupación %q", domain.ErrInvalidArgument, opts.GroupBy)
	}
	opts.GroupBy = strategy

	return opts, nil
}
