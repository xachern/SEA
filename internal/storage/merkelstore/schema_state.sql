CREATE DATABASE IF NOT EXISTS sea;

CREATE TABLE IF NOT EXISTS sea.state_paths
(
    partition_id UInt32,
    account_addr FixedString(20) CODEC(ZSTD(1)),
    block_number UInt64 CODEC(Delta, ZSTD(1)),
    state_nonce UInt64 CODEC(Delta, ZSTD(1)),
    state_balance String CODEC(ZSTD(1)),
    state_code_hash FixedString(32) CODEC(ZSTD(1)),
    state_storage_root FixedString(32) CODEC(ZSTD(1)),
    packed_state_proof String CODEC(ZSTD(1)),
    helper_refs String CODEC(ZSTD(1))
)
ENGINE = MergeTree
PARTITION BY partition_id
ORDER BY (account_addr, block_number)
SETTINGS index_granularity = 8192;
