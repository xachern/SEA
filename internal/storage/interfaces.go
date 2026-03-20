package storage

import "context"

// TransactionStore handles transaction-centric writes and reads.
type TransactionStore interface {
	EnsureSchema(ctx context.Context) error
	InsertTransactions(ctx context.Context, rows []TxRecord) error
	QueryTransactions(ctx context.Context, q TxQuery) ([]TxRecord, error)
}

// ProofStore handles StateTrie and StorageTrie proof persistence.
type ProofStore interface {
	EnsureSchema(ctx context.Context) error
	InsertStatePaths(ctx context.Context, rows []StatePathRecord) error
	InsertStoragePaths(ctx context.Context, rows []StoragePathRecord) error
	GetStatePathAtOrBefore(ctx context.Context, accountAddr []byte, blockNumber uint64, partitionIDs []uint32) (*StatePathRecord, error)
	GetStoragePathAtOrBefore(ctx context.Context, accountAddr []byte, slotID []byte, blockNumber uint64, partitionIDs []uint32) (*StoragePathRecord, error)
}

// SkipListStore handles block-skipping list persistence.
type SkipListStore interface {
	EnsureSchema(ctx context.Context) error
	UpsertBlockSkippingList(ctx context.Context, row BlockSkippingListRecord) error
	GetBlockSkippingList(ctx context.Context, partitionID uint32, accountAddr []byte) (*BlockSkippingListRecord, error)
}

// PartitionStore handles partition metadata operations.
type PartitionStore interface {
	EnsureSchema(ctx context.Context) error
	CreateOpenPartition(ctx context.Context, partitionID uint32, startBlock uint64) error
	SealPartition(ctx context.Context, partitionID uint32, endBlock uint64) error
	GetActivePartition(ctx context.Context) (*PartitionMetadata, error)
	ListOverlappingPartitions(ctx context.Context, startBlock uint64, endBlock uint64) ([]PartitionMetadata, error)
}
