--align with csv file
CREATE TABLE test1.txn_raw_ingest
(
    `blockNumber` UInt64,
    `timestamp` UInt64,
    `transactionHash` String,
    `from` String,
    `to` String,
    `toCreate` String,
    `fromIsContract` UInt8,
    `toIsContract` UInt8,
    `value` String,
    `gasLimit` UInt64,
    `gasPrice` UInt64,
    `gasUsed` UInt64,
    `callingFunction` String,
    `isError` String,
    `eip2718type` String,
    `baseFeePerGas` String,
    `maxFeePerGas` String,
    `maxPriorityFeePerGas` String
)
ENGINE = MergeTree
ORDER BY (`from`,`blockNumber`);

0 to 1m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/0to999999_BlockTransaction/0to999999_BlockTransaction.csv
1m to 2m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/1000000to1999999_BlockTransaction/1000000to1999999_BlockTransaction.csv
2m to 3m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/2000000to2999999_BlockTransaction/2000000to2999999_BlockTransaction.csv
3m to 4m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/3000000to3999999_BlockTransaction/3000000to3999999_BlockTransaction.csv
4m to 5m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/4000000to4999999_BlockTransaction/4000000to4999999_BlockTransaction.csv
5m to 6m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/5000000to5999999_BlockTransaction/5000000to5999999_BlockTransaction.csv
6m to 7m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/6000000to6999999_BlockTransaction/6000000to6999999_BlockTransaction.csv
7m to 8m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/7000000to7999999_BlockTransaction/7000000to7999999_BlockTransaction.csv
8m to 9m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/WD4T/xblock/blocktxn/8000000to8999999_BlockTransaction/8000000to8999999_BlockTransaction.csv
9m to 10m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/WD4T/xblock/blocktxn/9000000to9999999_BlockTransaction/9000000to9999999_BlockTransaction.csv
10m to 11m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/10000000to10999999_BlockTransaction/10000000to10999999_BlockTransaction.csv
11m to 12m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/11000000to11999999_BlockTransaction/11000000to11999999_BlockTransaction.csv
12m to 13m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/12000000to12999999_BlockTransaction/12000000to12999999_BlockTransaction.csv
13m to 13.25m -1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/13000000to13249999_BlockTransaction/13000000to13249999_BlockTransaction.csv
13.25m to 13.50m -1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/13250000to13499999_BlockTransaction/13250000to13499999_BlockTransaction.csv
13.50m to 13.75m -1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/13500000to13749999_BlockTransaction/13500000to13749999_BlockTransaction.csv
13.75m to 14m-1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/13750000to13999999_BlockTransaction/13750000to13999999_BlockTransaction.csv
14m to 14.25m -1
clickhouse-client --database=test1 --query="INSERT INTO txn_raw_ingest FORMAT CSV" < /media/cxa/4T_ETH/xblock-eth/blocktxn/14000000to14249999_BlockTransaction/14000000to14249999_BlockTransaction.csv




CREATE TABLE test1.txn_raw
(
    `blockNumber` UInt64 CODEC(Delta, ZSTD(1)),
    `timestamp`   UInt64 CODEC(Delta, ZSTD(1)),
    `ts` DateTime MATERIALIZED toDateTime(timestamp),
    `transactionHash` FixedString(66) CODEC(ZSTD(1)),

    `from` FixedString(42) CODEC(ZSTD(1)),
    `to`   FixedString(42) CODEC(ZSTD(1)),
    `toCreate` FixedString(42) CODEC(ZSTD(1)),
    `fromIsContract` UInt8,
    `toIsContract`   UInt8,
    `value` Float64 CODEC(Gorilla, ZSTD),

    `gasLimit` UInt64 CODEC(T64, ZSTD(1)),
    `gasPrice` UInt64 CODEC(T64, ZSTD(1)),
    `gasUsed`  UInt64 CODEC(T64, ZSTD(1)),

    `callingFunction` LowCardinality(String) CODEC(ZSTD(1)),

    `isError` String,
    `eip2718type` String,
    `baseFeePerGas` String,
    `maxFeePerGas` String,
    `maxPriorityFeePerGas` String,

    -- INDEX idx_from `from` TYPE bloom_filter(0.01) GRANULARITY 4,
    INDEX idx_to   `to`   TYPE bloom_filter(0.01) GRANULARITY 4
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (`from`, `blockNumber`);




INSERT INTO test1.txn_raw
SELECT
  toUInt64(blockNumber) AS blockNumber,
  toUInt64(timestamp) AS timestamp,
  toFixedString(transactionHash, 66) AS transactionHash,
  toFixedString(`from`, 42) AS `from`,
  toFixedString(`to`, 42) AS `to`,
  toFixedString(toCreate, 42) AS toCreate,
  toUInt8(fromIsContract) AS fromIsContract,
  toUInt8(toIsContract) AS toIsContract,
  `value`,
  toUInt64(gasLimit) AS gasLimit,
  toUInt64(gasPrice) AS gasPrice,
  toUInt64(gasUsed) AS gasUsed,
  callingFunction,
  isError,
  eip2718type,
  baseFeePerGas,
  maxFeePerGas,
  maxPriorityFeePerGas
FROM test1.txn_raw_ingest;



-- check mix and max block number
select count(*), min(blockNumber), max(blockNumber) from test1.txn_raw_ingest;
   ┌──count()─┬─min(blockNumber)─┬─max(blockNumber)─┐
1. │ 36334474 │            46147 │          3999999 │
   └──────────┴──────────────────┴──────────────────┘
-- fraud detection dataset range: [3865159,14293386]
select count(*), min(blockNumber), max(blockNumber) from test1.txn_raw;
   ┌────count()─┬─min(blockNumber)─┬─max(blockNumber)─┐
1. │ 1450033784 │          3865159 │         14249999 │
   └────────────┴──────────────────┴──────────────────┘
drop table test1.txn_raw_ingest;






SELECT
    blockNumber AS BlockNumber,
    toDateTime(timestamp) AS TimeStamp,
    hex(unhex(substring(transactionHash, 3))) AS TxHash,  
    `from`,  -- 使用反引号来引用保留字
    hex(unhex(substring(`from`, 3))) AS FromAddr,  -- 同样，引用`from`列
    `to`,  -- 使用反引号来引用`to`
    hex(unhex(substring(`to`, 3))) AS ToAddr,  -- 同样，引用`to`列
    toCreate AS ToCreate,
    fromIsContract AS FromIsContract,
    toIsContract AS ToIsContract,
    toFloat64(value) AS Value
FROM test1.txn_raw
LIMIT 5;

SELECT
    hex(`from`),
    hex(`to`)
FROM test1.txn_raw
WHERE from = unhex('0000000000B75A6C9297AF2591345626E5A8A66F')
LIMIT 3;




CREATE TABLE test1.txn
(
   `BlockNumber` UInt64 CODEC(Delta, ZSTD),
    `TimeStamp` DateTime CODEC(DoubleDelta, ZSTD),
    `TxHash` FixedString(32) CODEC(ZSTD),
    `FromAddr` FixedString(20) CODEC(ZSTD),
    `ToAddr` FixedString(20) CODEC(ZSTD),
    `ToCreate` String CODEC(ZSTD),
    `FromIsContract` UInt8 CODEC(T64, ZSTD),
    `ToIsContract` UInt8 CODEC(T64, ZSTD),
    `Value` Float64 CODEC(Gorilla, ZSTD),
    `GasLimit` UInt64 CODEC(Delta, ZSTD),
    `GasPrice` UInt64 CODEC(DoubleDelta, ZSTD),
    `GasUsed` UInt64 CODEC(DoubleDelta, ZSTD),
    `CallingFunction` String,
    `IsError` String,
    `Eip2718type` String,
    `BaseFeePerGas` String,
    `MaxFeePerGas` String,
    `MaxPriorityFeePerGas` String
)
ENGINE = MergeTree
ORDER BY (FromAddr, BlockNumber, ToAddr)
PARTITION BY intdiv(blockNumber, 7200)
SETTINGS index_granularity = 8192;

-- insert 2.5M blocks
INSERT into test1.txn
select 
   blockNumber AS BlockNumber,
   toDateTime(timestamp) AS TimeStamp,
   unhex(substring(transactionHash, 3)) AS TxHash,  
   unhex(substring(`from`, 3)) AS FromAddr,  -- 同样，引用`from`列
   unhex(substring(`to`, 3)) AS ToAddr,  -- 同样，引用`to`列
   toCreate AS ToCreate,
   fromIsContract AS FromIsContract,
   toIsContract AS ToIsContract,
   toFloat64(value) AS Value,
   gasLimit AS GasLimit,
   gasPrice AS GasPrice,
   gasUsed AS GasUsed,
   callingFunction AS CallingFunction,
   isError AS IsError,
   eip2718type AS Eip2718type,
   baseFeePerGas AS BaseFeePerGas,
   maxFeePerGas AS MaxFeePerGas,
   maxPriorityFeePerGas AS MaxPriorityFeePerGas
from test1.txn_raw
where blockNumber <= 2500000;

0 rows in set. Elapsed: 6.283 sec. Processed 11.78 million rows, 3.93 GB (1.88 million rows/s., 625.57 MB/s.)
Peak memory usage: 855.84 MiB.

select count(*) from test1.txn;
   ┌──count()─┐
1. │ 11775892 │ -- 11.78 million
   └──────────┘

time clickhouse-client --query="SELECT * FROM test1.txn" --format=CSV > data.csv


CREATE TABLE test1.txn_ingest2
(
   `BlockNumber` UInt64 CODEC(Delta, ZSTD),
    `TimeStamp` DateTime CODEC(DoubleDelta, ZSTD),
    `TxHash` FixedString(32) CODEC(ZSTD),
    `FromAddr` FixedString(20) CODEC(ZSTD),
    `ToAddr` FixedString(20) CODEC(ZSTD),
    `ToCreate` String CODEC(ZSTD),
    `FromIsContract` UInt8 CODEC(T64, ZSTD),
    `ToIsContract` UInt8 CODEC(T64, ZSTD),
    `Value` Float64 CODEC(Gorilla, ZSTD),
    `GasLimit` UInt64 CODEC(Delta, ZSTD),
    `GasPrice` UInt64 CODEC(DoubleDelta, ZSTD),
    `GasUsed` UInt64 CODEC(DoubleDelta, ZSTD),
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

-- insert from data.csv
time clickhouse-client --database=test1 --query="INSERT INTO txn_ingest2 FORMAT CSV" < data.csv

9.52s user 0.69s system 213% cpu 4.783 tota

select count(*) from test1.txn_ingest2;




CREATE TABLE test2.account_state
(
    `Address` String,
    `BlockNumber` UInt32 CODEC(Delta, ZSTD),
    `Balance` Float64 CODEC(Delta, ZSTD),
    `Nonce` UInt32 CODEC(DoubleDelta, ZSTD)
)
ENGINE = MergeTree
ORDER BY (Address, BlockNumber)
SETTINGS index_granularity = 8192

CREATE TABLE test2.agg_account_state
(
    `Address` String,
    `BlockNumber` UInt32 CODEC(Delta, ZSTD),
    `CurBalance` Float64 CODEC(Delta, ZSTD),
    `MaxBalance` Float64 CODEC(Delta, ZSTD),
    `MinBalance` Float64 CODEC(Delta, ZSTD),
    `AvgBalance` Float64 CODEC(Delta, ZSTD),
    `InDegree` UInt32 CODEC(DoubleDelta, ZSTD),
    `OutDegree` UInt32 CODEC(DoubleDelta, ZSTD),
    `InAmount` Float64 CODEC(Delta, ZSTD),
    `OutAmount` Float64 CODEC(Delta, ZSTD),
)
ENGINE = MergeTree
ORDER BY (Address, BlockNumber)
SETTINGS index_granularity = 8192

active account
order by (blockNumber, addr)



CREATE TABLE test1.addr_degree
(
    `Addr` FixedString(20) CODEC(ZSTD),
    `TotalDegree` UInt64 CODEC(ZSTD),
    `InDegree` UInt64 CODEC(ZSTD),
    `OutDegree` UInt64 CODEC(ZSTD)
)
ENGINE = MergeTree
ORDER BY Addr;


-- account degree until 1M blocks
INSERT INTO test1.addr_degree (Addr, Degree, Indegree, Outdegree)
SELECT
    Addr,
    COUNT(*) AS Degree,
    SUM(IsReceiver) AS Indegree,
    SUM(IsSender) AS Outdegree
FROM
(
    SELECT
        FromAddr AS Addr,
        1 AS IsSender,
        0 AS IsReceiver
    FROM test1.txn
    WHERE BlockNumber <= 1000000
    UNION ALL
    SELECT
        ToAddr AS Addr,
        0 AS IsSender,
        1 AS IsReceiver
    FROM test1.txn
    WHERE BlockNumber <= 1000000
)
GROUP BY Addr;

select count(*) from addr_degree;
   ┌─count()─┐
1. │   55370 │
   └─────────┘



SELECT
    CASE
        WHEN Degree = 0 THEN '[0]'
        WHEN Degree BETWEEN 1 AND 5 THEN '[1,5]'
        WHEN Degree BETWEEN 6 AND 10 THEN '[6,10]'
        WHEN Degree BETWEEN 11 AND 100 THEN '[11,100]'
        WHEN Degree BETWEEN 101 AND 1000 THEN '[101,1000]'
        WHEN Degree BETWEEN 1001 AND 10000 THEN '[1k,10k]'
        WHEN Degree BETWEEN 10001 AND 100000 THEN '[10k,100k]'
        WHEN Degree BETWEEN 100001 AND 1000000 THEN '[100k,1m]'
        WHEN Degree BETWEEN 1000001 AND 10000000 THEN '[1m,10m]'
        WHEN Degree BETWEEN 10000001 AND 100000000 THEN '[10m,100m]'
        WHEN Degree BETWEEN 100000001 AND 1000000000 THEN '[100m,1b]'
        WHEN Degree BETWEEN 1000000001 AND 4294967295 THEN '[1b,uint32 max]'
        WHEN Degree BETWEEN 4294967296 AND 18446744073709551615 THEN '[uint32 max,uint64 max]'
        ELSE 'uint64 +'
    END AS degree_range,
    COUNT(*) AS count
FROM test1.addr_degree
GROUP BY degree_range
ORDER BY MIN(Degree);

   ┌─degree_range─┬─count─┐
1. │ [1,5]        │ 40735 │
2. │ [6,10]       │  5001 │
3. │ [11,100]     │  6658 │
4. │ [101,1000]   │  2695 │
5. │ [1k,10k]     │   251 │
6. │ [10k,100k]   │    27 │
7. │ [100k,1m]    │     3 │
   └──────────────┴───────┘