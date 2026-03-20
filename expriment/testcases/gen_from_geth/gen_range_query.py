import json
import random
import os
from collections import OrderedDict
from web3 import Web3

def fetch_accounts(query_count, start_block, filename):
    queries = set() # (addr) 
    total_query_count = 0
    block_number = start_block
    # 记录上一次打印日志时的 queries 大小
    last_log_count = 0

    with open(filename, 'w') as f:
        while len(queries) < query_count:
            try:
                # Fetch block header
                block_txn_num = w3.eth.get_block_transaction_count(block_number)
                if(block_txn_num == 0):
                    block_number += 1
                    continue

                block_header = w3.eth.get_block(block_number)
                txns = block_header['transactions']
                addr_set =set()
                for txn_hash in txns:
                    txn = w3.eth.get_transaction(txn_hash)
                    from_addr = txn['from']
                    to_addr = txn['to']
                    # filter null address
                    if from_addr is not None and from_addr not in queries:
                        queries.add(from_addr)
                    if to_addr is not None and to_addr not in queries:
                        queries.add(to_addr)
                    
                    # print log
                    if len(queries) >= last_log_count + 100:
                        print(f"Read block {block_number}, total unique addresses: {len(queries)}")
                        last_log_count = len(queries)  
                
                block_number += 1
            except Exception as e:
                print(f"Error fetching block {block_number}: {e}")
            
            
        # write to file
        if len(queries) > query_count:
            queries = random.sample(queries, query_count)
        if len(queries) > 0:
            for query in queries:
                f.write(f"{query}\n")
            total_query_count += len(queries)
        print(f"Successfully generate {total_query_count} queries")
        print(f"Last block number: {block_number}")

        return block_number


# /home/cxa/code/geth/geth-1.13.14/geth \
#     --state.scheme hash --syncmode full --gcmode archive \
#     --datadir /media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb \
#     --db.engine pebble \
#     --authrpc.jwtsecret /home/cxa/code/geth/prysm/jwt.hex \
#     --http \
#     --authrpc.addr localhost \
#     --authrpc.port 8551 \
#     --maxpeers 0 \
#     --log.file /media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth.log

# Path to your IPC file
ipc_path = '/media/cxa/4T_ETH/eth/eth_hash2m_pebbeldb/geth.ipc'

# [1912208,2002309]
start_block = 1912208

# timeout (in seconds)
timeout = 60

query_count = 10000
query_file = f'./range_query_{query_count}_addrs_{start_block}.txt'

# Connect to the IPC interface
w3 = Web3(Web3.IPCProvider(ipc_path, timeout=timeout))
if w3.isConnected():
    print("Connected to Geth via IPC")

# Fetch accounts, iteratively from start_block to next block
end_block = fetch_accounts(query_count, start_block, query_file)

# rename the file:
new_query_file = f'./range_query_{query_count}_addrs_{start_block}_{end_block}.txt'
os.rename(query_file, new_query_file)