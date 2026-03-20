# SEA-Open: Authenticated Off-Chain Ethereum Analytics

SEA is a project targets fast, account-centric analytics over Ethereum history, with verifiable results.

SEA a practical system that can:
- ingest Ethereum blocks continuously,
- store transaction and state/proof data in time-partitioned structures,
- serve analytical and authenticated queries efficiently,


## Core Components

1. Data Ingestor
- Reads block batches from Geth.
- Extracts transactions, account state updates, and contract storage updates.
- Writes data to active time partitions.

2. Query Processor
- Receives analytical/authenticated query requests.
- Prunes partitions by time/account filters.
- Reads TStore and MerkelStore and returns result plus proof material.

3. TStore (Transaction Store)
- ClickHouse-backed time-partitioned transaction store.
- Main table family centers on tx_records.
- Optimized for account-centric scans and aggregations.

4. MerkelStore (MPT-Oriented Store)
- ClickHouse-backed proof/state store.
- Includes:
  - state_paths,
  - storage_paths,
  - block_skipping_lists.
- Supports authenticated point and range queries.


## High Level Architecture

1. Ingestor extracts blockchain data from Geth.
2. Storage layer writes into:
- TStore for transactions,
- MerkelStore for packed proofs and skip lists,
- partition metadata for lifecycle management.
3. Query processor plans and executes analytical/authenticated queries.


## Repository structure (Current)
- cmd/sea-ingestor: ingest daemon entrypoint
- cmd/sea-server: query service entrypoint
- cmd/sea-bench: benchmark runner entrypoint
- internal/ingestor: ingestion workflow
- internal/queryprocessor: query planning and verification orchestration
- internal/storage: storage interfaces and implementations
  - tstore
  - merkelstore
  - metadata