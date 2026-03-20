/home/cxa/code/geth/go-ethereum-1.13.14/build/bin/geth \
    --datadir /media/cxa/4T_ETH/eth/eth_test2_hash_leveldb \
    --state.scheme hash \
    --syncmode full \
    --gcmode archive \
    --db.engine leveldb \
    --snapshot=false \
    --history.state 0 \
    --history.transactions 0 \
    --http \
    --http.addr 0.0.0.0 \
    --http.port 8545 \
    --authrpc.jwtsecret /home/cxa/code/geth/prysm/jwt.hex \
    --authrpc.addr localhost \
    --authrpc.port 8551 \
    --cache 32768 \
    --metrics \
    --log.file /media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth.log

    # --maxpeers 0 \
    # --log.file /media/cxa/4T_ETH/eth/eth_test_hash_leveldb/geth.log
    
/home/cxa/code/geth/go-ethereum-1.13.14/build/bin/geth \
    --datadir /media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup \
    --state.scheme hash \
    --syncmode full \
    --gcmode archive \
    --db.engine leveldb \
    --snapshot=false \
    --history.state 0 \
    --history.transactions 0 \
    --authrpc.jwtsecret /home/cxa/code/geth/prysm/jwt.hex \
    --authrpc.addr localhost \
    --authrpc.port 8551 \
    --cache 10240 \
    --metrics \
    --maxpeers 0 \
    --http \
    --http.addr "127.0.0.1" \
    --http.port "8545" \
    --http.api "eth,net,web3,debug" \
    --metrics \
    --metrics.addr "127.0.0.1" \
    --metrics.port "6060" \
    --log.file /media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth.log

curl http://127.0.0.1:6060/debug/metrics/prometheus > geth_metrics.txt

curl -X POST --data '{"jsonrpc":"2.0","method":"debug_metrics","params":[true],"id":1}' -H "Content-Type: application/json" http://127.0.0.1:8545
# /home/cxa/code/geth/go-ethereum/build/bin/geth \
#     --state.scheme hash \
#     --syncmode full \
#     --gcmode archive \
#     --datadir /media/cxa/4T_ETH/eth/eth_test_hash_leveldb \
#     --db.engine pebble \
#     --authrpc.jwtsecret /home/cxa/code/geth/prysm/jwt.hex \
#     --http \
#     --authrpc.addr localhost \
#     --authrpc.port 8551 \
#     --cache 8192 \
#     --cache.database 75 \
#     --cache.trie 50 \
#     --metrics \
#     --log.file /media/cxa/4T_ETH/eth/eth_test_hash_leveldb/geth.log

# /home/cxa/code/geth/go-ethereum/build/bin/geth attach --datadir /media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup
