import json
import random
from collections import OrderedDict
from web3 import Web3

def fetch_random_blocks_with_txns(query_count, start_block, end_block, filename):
    selected_blocks = set()  # To store unique block numbers
    queries = set() # (addr, block number) tuples
    total_query_count = 0

    with open(filename, 'w') as f:
        while len(queries) < query_count:
            # Randomly pick a block number
            block_number = random.randint(start_block, end_block)

            # Check if block has already been selected
            if block_number in selected_blocks:
                continue  # Skip if the block is already chosen

            try:
                # Fetch block header
                block_txn_num = w3.eth.get_block_transaction_count(block_number)
                if(block_txn_num == 0):
                    continue
                
                selected_blocks.add(block_number)
                block_header = w3.eth.get_block(block_number)
                txns = block_header['transactions']
                addr_set =set()
                # todo randomly select some addresses
                for txn_hash in txns:
                    txn = w3.eth.get_transaction(txn_hash)
                    from_addr = txn['from']
                    to_addr = txn['to']
                    # filter null address
                    if from_addr is not None and from_addr not in addr_set:
                        addr_set.add(from_addr)
                        queries.add((from_addr,block_number))
                    if to_addr is not None and to_addr not in addr_set:
                        queries.add((to_addr, block_number))

                # Write to file
                if (len(queries)/10)%10 == 0:
                    # each tuple as a line in the format "address,block_number"
                    for query in queries:
                        f.write(f"{query[0]},{query[1]}\n")

                    total_query_count += len(queries)
                    queries = set()

                    print(f"generate {total_query_count} queries.")
                    if(total_query_count >= query_count):
                        break

            except Exception as e:
                print(f"Error fetching block {block_number}: {e}")
        if(len(queries) > 0 and total_query_count < query_count):
            for query in queries:
                f.write(f"{query[0]},{query[1]}\n")
            total_query_count += len(queries)
            queries = []
        print(f"Successfully generate {total_query_count} queries")


# /home/cxa/code/geth/go-ethereum/build/bin/geth \
#     --state.scheme hash --syncmode full --gcmode archive \
#     --datadir /mnt/ETH_4T/eth/eth_hash2m_pebbeldb \
#     --db.engine pebble \
#     --authrpc.jwtsecret /home/cxa/code/geth/prysm/jwt.hex \
#     --http \
#     --authrpc.addr localhost \
#     --authrpc.port 8551 \
#     --maxpeers 0 \
#     --log.file /mnt/ETH_4T/eth/eth_hash2m_pebbeldb/geth.log

# Path to your IPC file
ipc_path = '/mnt/ETH_4T/eth/eth_hash2m_pebbeldb/geth.ipc'


start_block = 1990000 
end_block = 2000000
total_leaf_num = 654954
# timeout (in seconds)
timeout = 60
query_file = f'./random_query_{start_block}_{end_block}.txt'
query_count = 10000

# Connect to the IPC interface
w3 = Web3(Web3.IPCProvider(ipc_path, timeout=timeout))
if w3.isConnected():
    print("Connected to Geth via IPC")

# Fetch 100 random blocks with at least 1 transaction between block 620,000 and 700,000
fetch_random_blocks_with_txns(query_count, start_block, end_block, query_file)