package ports

import (
	"context"

	"github.com/MiguelFPP/frtop/internal/domain"
)

// SystemService reads the CPU, memory and processes of the host.
type SystemService interface {
	SystemSnapshot(ctx context.Context) (domain.SystemSnapshot, error)
	Threads(ctx context.Context, target domain.ProcessRef) ([]domain.ThreadInfo, error)
	Memory(ctx context.Context, target domain.ProcessRef) (domain.MemoryDetail, error)
}
