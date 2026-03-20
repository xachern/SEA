CREATE DATABASE IF NOT EXISTS sea;

CREATE TABLE IF NOT EXISTS sea.partition_metadata
(
    partition_id UInt32,
    start_block UInt64,
    end_block UInt64,
    status Enum8('open' = 1, 'sealed' = 2),
    created_at DateTime,
    sealed_at Nullable(DateTime)
)
ENGINE = ReplacingMergeTree(created_at)
ORDER BY (partition_id)
SETTINGS index_granularity = 8192;
