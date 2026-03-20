package tstore

import (
	"context"

	"myeth/internal/storage"
)

// Writer keeps write-path logic explicit for future batching/compaction policies.
type Writer struct {
	repo *Repository
}

func NewWriter(repo *Repository) *Writer {
	return &Writer{repo: repo}
}

func (w *Writer) InsertTransactions(ctx context.Context, rows []storage.TxRecord) error {
	return w.repo.InsertTransactions(ctx, rows)
}
