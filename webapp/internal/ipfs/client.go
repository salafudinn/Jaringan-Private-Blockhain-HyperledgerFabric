package ipfs

import (
	"context"
	"errors"
)

var (
	// ErrNotFound indicates the requested CID does not exist in IPFS.
	ErrNotFound = errors.New("ipfs object not found")
	// ErrUnavailable indicates the IPFS node could not be reached.
	ErrUnavailable = errors.New("ipfs service unavailable")
)

// Client abstracts off-chain document storage on IPFS Kubo or a local mock store.
type Client interface {
	Add(ctx context.Context, filename string, data []byte) (string, error)
	Cat(ctx context.Context, cid string) ([]byte, error)
	Health(ctx context.Context) (string, error)
}
