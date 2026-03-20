CREATE DATABASE IF NOT EXISTS sea;

CREATE TABLE IF NOT EXISTS sea.tx_records
(
    partition_id UInt32,
    block_number UInt64 CODEC(Delta, ZSTD(1)),
    block_timestamp DateTime CODEC(DoubleDelta, ZSTD(1)),
    tx_hash FixedString(32) CODEC(ZSTD(1)),
    from_addr FixedString(20) CODEC(ZSTD(1)),
    to_addr FixedString(20) CODEC(ZSTD(1)),
    value Float64 CODEC(Gorilla, ZSTD(1)),
    gas_limit UInt64 CODEC(Delta, ZSTD(1)),
    gas_price UInt64 CODEC(DoubleDelta, ZSTD(1)),
    gas_used UInt64 CODEC(DoubleDelta, ZSTD(1)),
    from_is_contract UInt8 CODEC(T64, ZSTD(1)),
    to_is_contract UInt8 CODEC(T64, ZSTD(1)),
    INDEX idx_to_addr to_addr TYPE bloom_filter(0.01) GRANULARITY 4
)
ENGINE = MergeTree
PARTITION BY partition_id
ORDER BY (from_addr, block_number, to_addr)
SETTINGS index_granularity = 8192;
