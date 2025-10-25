package zfs

import "context"

// Dataset holds identity and a subset of ZFS properties/attributes.
type Dataset struct {
	Name       string
	Type       string            // e.g., "filesystem", "snapshot", "volume"
	Properties map[string]string // normalized string props: "used", "avail", "mountpoint", etc.
}

// API is the consumer-facing interface.
type API interface {
	// ListDatasets returns names of all datasets (recursive).
	ListDatasets(ctx context.Context) ([]string, error)

	// GetDataset returns properties for the named dataset.
	GetDataset(ctx context.Context, name string) (*Dataset, error)

	// GetAllDatasets returns properties for all datasets.
	GetAllDatasets(ctx context.Context) ([]Dataset, error)
}

// New returns the default implementation backed by libzfs_core.
func New() (API, error) {
	return newLZCAPI()
}
