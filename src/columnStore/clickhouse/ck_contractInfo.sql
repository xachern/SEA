CREATE TABLE contractInfo
(
    address String,
    createdBlockNumber UInt64,
    createdTimestamp DateTime,
    createdTransactionHash String,
    creator String,
    creatorIsContract UInt8,
    createValue Decimal128(18),
    creationCode String,
    contractCode String
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(createdTimestamp)
ORDER BY (createdBlockNumber, address)
SETTINGS index_granularity = 8192;


clickhouse-client \
--query="INSERT INTO test1.contractInfo FORMAT CSVWithNames" \
--input_format_allow_errors_num=10 \
< /media/cxa/4T_ETH/xblock/ContractInfo/0to999999_ContractInfo/0to999999_ContractInfo.csv

clickhouse-client --query="SELECT * FROM test1.contractInfo limit 5"

-- 1000 account during  [6w] 
clickhouse-client \
--query="SELECT address FROM test1.contractInfo WHERE createdBlockNumber BETWEEN 10000 AND 50000 limit 1000" \
> /home/cxa/code/geth/state_trie_traversal/test_hash/point_storage_query/contract_blk_5w_cnt_1k.csv
