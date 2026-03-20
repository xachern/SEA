-- [1m,5m-1], [7m,12m-1],[13m,13.75m -1]
select min(blockNumber), max(blockNumber) from test1.txn_raw
   ┌─min(blockNumber)─┬─max(blockNumber)─┐
1. │            46147 │          2999998 │
   └──────────────────┴──────────────────┘
   
select min(blockNumber), max(blockNumber) from test1.txn_p1_sample3
   ┌─min(blockNumber)─┬─max(blockNumber)─┐
1. │          7000000 │         10368090 │
   └──────────────────┴──────────────────┘

select min(blocknumber), max(blocknumber) from test1.txns_time_centric_opt
   ┌─min(blocknumber)─┬─max(blocknumber)─┐
1. │          8000000 │          8999999 │
   └──────────────────┴──────────────────┘

-- check size of each table 
select parts.database,
        parts.table,
       columns.compressed_size,
       columns.uncompressed_size,
       columns.compression_ratio
from (
    select table,
        formatReadableSize(sum(data_uncompressed_bytes))          AS uncompressed_size,
        formatReadableSize(sum(data_compressed_bytes))            AS compressed_size,
        round(sum(data_uncompressed_bytes) / sum(data_compressed_bytes), 3) AS  compression_ratio
        from system.columns
        group by table
    ) columns
    right join (
    select table,
            database,
           sum(rows)                                            as rows,
           formatReadableSize(sum(bytes))                       as disk_size,
           formatReadableSize(sum(primary_key_bytes_in_memory)) as primary_keys_size,
           sum(bytes)                                           as bytes_size
    from system.parts
    where active 
    group by database, table
    ) parts on columns.table = parts.table
order by parts.bytes_size desc;
-- order by parts.table desc;


-- check each column
SELECT 
    column,
    formatReadableSize(SUM(column_data_uncompressed_bytes)) AS uncompressed_size,
    formatReadableSize(SUM(column_data_compressed_bytes)) AS compressed_size
FROM system.parts_columns
WHERE table = 'txn' -- 用您的表名替换
    AND database = 'test1' -- 用您的数据库名替换
GROUP BY column
ORDER BY SUM(column_data_compressed_bytes) DESC;


-- check mix and max block number
select min(BlockNumber), max(BlockNumber) from test1.txn;

-- unique account number: union from and to
SELECT uniqExact(addr) AS unique_values_count
FROM (
    SELECT `FromAddr` AS addr FROM test1.txn where `BlockNumber` >= 1912208 and `BlockNumber` <= 2002207
    UNION ALL
    SELECT `ToAddr` AS addr FROM test1.txn where `BlockNumber` >= 1912208 and `BlockNumber` <= 2002207
) AS combined