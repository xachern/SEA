select Value from test1.txn limit 3;
select toDecimal32(Value,8) from test1.txn limit 2;
select toFloat64(Value) from test1.txn limit 2;
UInt128
select toUInt128(Value) from test1.txn limit 2;

-- check mix and max block number
select min(BlockNumber), max(BlockNumber) from test1.txn;
select min(blockNumber), max(blockNumber) from test1.txn_raw;

-- unique account number: union from and to
SELECT uniqExact(addr) AS unique_values_count
FROM (
    SELECT `FromAddr` AS addr FROM test1.txn
    UNION ALL
    SELECT `ToAddr` AS addr FROM test1.txn
) AS combined

-- scan tx by block, weekly report
-- select AVG(Value) from test1.txn where BlockNumber >= 1912208 and BlockNumber <= 2002207;
-- AvgTxAmount
select AVG(Value) from test1.txn where BlockNumber >= 1950000 and BlockNumber <= 2000000;
-- TxCount
select count(*) from test1.txn where BlockNumber >= 1950000 and BlockNumber <= 2000000;
-- average TxPerBlock
select count(*)/(max(BlockNumber)-min(BlockNumber)+1) from test1.txn;
select count(*)/(max(blockNumber)-min(blockNumber)+1) from test1.txn_raw where blockNumber >= 1950000 and blockNumber <= 2000000;


-- scan tx by account, block, weekly report
-- 0xF0076513166AAf9b8A7Ce33B9D0f7ee73A926393
select BlockNumber,hex(TxHash),hex(FromAddr),hex(ToAddr) from test1.txn where `FromAddr`==unhex(substring('0xF0076513166AAf9b8A7Ce33B9D0f7ee73A926393', 3)) limit 10;
select BlockNumber,hex(TxHash),hex(FromAddr),hex(ToAddr) from test1.txn where `FromAddr`==unhex('F0076513166AAf9b8A7Ce33B9D0f7ee73A926393') limit 10;
-- AvgOutAmount
select AVG(Value) from test1.txn where `FromAddr`==unhex(substring('0xF0076513166AAf9b8A7Ce33B9D0f7ee73A926393', 3)) and BlockNumber >= 1950000 and BlockNumber <= 2000000;
select AVG(Value) from test1.txn where `FromAddr`==unhex('F0076513166AAf9b8A7Ce33B9D0f7ee73A926393') and BlockNumber >= 1950000 and BlockNumber <= 2000000;
select AVG(Value) from test1.txn where `FromAddr`==unhex('F0076513166AAf9b8A7Ce33B9D0f7ee73A926393') and BlockNumber >= 1780000 and BlockNumber <= 2000000;
-- OutDegree
select count(*) from test1.txn where `FromAddr`==unhex('F0076513166AAf9b8A7Ce33B9D0f7ee73A926393') and BlockNumber >= 1950000 and BlockNumber <= 2000000;


-- tmp, for space size test
CREATE TABLE test1.tmp1
(
   `BlockNumber` UInt64,
    `TimeStamp` DateTime,
    `TxHash` FixedString(32),
    `FromAddr` FixedString(20),
    `ToAddr` FixedString(20),
    `ToCreate` String,
    `FromIsContract` UInt8,
    `ToIsContract` UInt8,
    `Value` Float64,
    `GasLimit` UInt64,
    `GasPrice` UInt64,
    `GasUsed` UInt64,
    `CallingFunction` String,
    `IsError` String,
    `Eip2718type` String,
    `BaseFeePerGas` String,
    `MaxFeePerGas` String,
    `MaxPriorityFeePerGas` String
)
ENGINE = MergeTree
ORDER BY (FromAddr, BlockNumber, ToAddr)
PARTITION BY sipHash64(FromAddr) % 32
SETTINGS index_granularity = 8192;

-- insert into test1.tmp1 select * from test1.txn where BlockNumber >= 1912208 and BlockNumber <= 2002207;
insert into test1.tmp1 select * from test1.txn where BlockNumber >= 1910000 and BlockNumber <= 2000000;