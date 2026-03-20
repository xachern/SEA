CREATE DATABASE IF NOT EXISTS sea;

CREATE TABLE IF NOT EXISTS sea.storage_paths
(
    partition_id UInt32,
    account_addr FixedString(20) CODEC(ZSTD(1)),
    slot_id FixedString(32) CODEC(ZSTD(1)),
    block_number UInt64 CODEC(Delta, ZSTD(1)),
    slot_value String CODEC(ZSTD(1)),
    packed_storage_proof String CODEC(ZSTD(1)),
    helper_refs String CODEC(ZSTD(1))
)
ENGINE = MergeTree
PARTITION BY partition_id
ORDER BY (account_addr, slot_id, block_number)
SETTINGS index_granularity = 8192;
