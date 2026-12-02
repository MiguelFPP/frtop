//go:build !linux

package procfs

import (
	"context"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
)

var _ ports.SystemService = (*Service)(nil)

// SystemSnapshot reports that the platform has no proc mount.
func (s *Service) SystemSnapshot(ctx context.Context) (domain.SystemSnapshot, error) {
	return domain.SystemSnapshot{}, unsupported()
}

// Threads reports that the platform has no proc mount.
func (s *Service) Threads(ctx context.Context, target domain.ProcessRef) ([]domain.ThreadInfo, error) {
	return nil, unsupported()
}

// Memory reports that the platform has no proc mount.
func (s *Service) Memory(ctx context.Context, target domain.ProcessRef) (domain.MemoryDetail, error) {
	return domain.MemoryDetail{}, unsupported()
}
