package main

import (
	"context"
	"fmt"
	"log"

	"myeth/internal/adapters/clickhouse"
	"myeth/internal/adapters/geth"
	"myeth/internal/config"
	"myeth/internal/ingestor"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	extractor := geth.NewExtractorStub()
	txStore := clickhouse.NewTransactionStoreStub()
	proofStore := clickhouse.NewProofStoreStub()
	skipStore := clickhouse.NewSkipListStoreStub()
	partitionStore := clickhouse.NewPartitionStoreStub()
	checkpointStore := clickhouse.NewCheckpointStoreStub()

	svc := ingestor.NewService(
		extractor,
		txStore,
		proofStore,
		skipStore,
		partitionStore,
		checkpointStore,
	)

	if err = svc.RunBatch(context.Background(), cfg.IngestStartBlock, cfg.IngestEndBlock); err != nil {
		log.Fatalf("run batch: %v", err)
	}

	fmt.Printf("sea-ingestor scaffold executed range [%d, %d]\n", cfg.IngestStartBlock, cfg.IngestEndBlock)
}
