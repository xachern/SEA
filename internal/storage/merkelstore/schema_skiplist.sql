CREATE DATABASE IF NOT EXISTS sea;

CREATE TABLE IF NOT EXISTS sea.block_skipping_lists
(
    partition_id UInt32,
    account_addr FixedString(20) CODEC(ZSTD(1)),
    updated_blocks String CODEC(ZSTD(1)),
    updated_at DateTime DEFAULT now()
)
ENGINE = ReplacingMergeTree(updated_at)
PARTITION BY partition_id
ORDER BY (partition_id, account_addr)
SETTINGS index_granularity = 8192;
