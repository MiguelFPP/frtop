package domain

import "testing"

func TestMemoryDetailSharedAndPrivate(t *testing.T) {
	detail := MemoryDetail{
		PSS:          700,
		SharedClean:  100,
		SharedDirty:  20,
		PrivateClean: 500,
		PrivateDirty: 80,
	}

	if got, want := detail.Shared(), uint64(120); got != want {
		t.Errorf("Shared() = %d, want %d", got, want)
	}
	if got, want := detail.Private(), uint64(580); got != want {
		t.Errorf("Private() = %d, want %d", got, want)
	}
}
