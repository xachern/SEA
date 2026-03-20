package main

import (
	"fmt"
	"log"

	"myeth/internal/adapters/clickhouse"
	"myeth/internal/config"
	"myeth/internal/queryprocessor"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	txStore := clickhouse.NewTransactionStoreStub()
	proofStore := clickhouse.NewProofStoreStub()
	partitionStore := clickhouse.NewPartitionStoreStub()
	_ = queryprocessor.NewService(txStore, proofStore, partitionStore)

	fmt.Printf("sea-server scaffold ready on %s\n", cfg.HTTPAddr)
}
