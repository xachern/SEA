package tstore

import (
	"context"

	"myeth/internal/storage"
)

// Reader isolates read-path logic for account-centric queries.
type Reader struct {
	repo *Repository
}

func NewReader(repo *Repository) *Reader {
	return &Reader{repo: repo}
}

func (r *Reader) QueryTransactions(ctx context.Context, q storage.TxQuery) ([]storage.TxRecord, error) {
	return r.repo.QueryTransactions(ctx, q)
}
