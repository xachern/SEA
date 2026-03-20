import json
from web3 import Web3
import time

# Path to your IPC file
ipc_path = '/home/cxa/eth-data/eth_hash2/geth.ipc'
# timeout (in seconds)
timeout = 60
leaf_address_file = 'random_addr_blk.txt'
test_result_file = 'get_proof_test_results.txt'

# Connect to the IPC interface
w3 = Web3(Web3.IPCProvider(ipc_path, timeout=timeout))
if w3.isConnected():
    print("Connected to Geth via IPC")

# block_number = 700000


def test_get_proof_performance(leaf_address_file, result_file):
    total_queries = 0
    total_latency = 0
    latencies = []
    
    queries = [] # addr, block_number tuples
    # Read the leaf_addresses.json file
    with open(leaf_address_file, 'r') as f:
        for line in f:
            line = line.strip()
            if line:
                addr, block = line.split(',')
                queries.append((addr.strip('"'), int(block)))

    # Open result file for writing
    with open(result_file, 'w') as rf:
        # Start the test
        start_time = time.time()

        for query in queries:
            addr = query[0]
            block_number = query[1]
            try:
                addr = w3.to_checksum_address(addr)

                # Measure the latency of get_proof
                start_query_time = time.time()
                proof = w3.eth.get_proof(addr, [], block_number)
                end_query_time = time.time()
                print(proof)

                # Calculate latency
                latency = end_query_time - start_query_time
                latencies.append(latency)
                total_latency += latency
                total_queries += 1

                # Write latency result to file
                rf.write(f"{total_queries},{latency:.6f}\n")
                if total_queries%100 == 0:
                    print(f"Query {total_queries}: Latency = {latency:.6f} seconds")

            except Exception as e:
                print(f"Error with query {total_queries} (address: {addr}, block: {block_number}): {e}")

        # End the test
        end_time = time.time()
        total_time = end_time - start_time

        # Calculate QPS
        if total_time > 0:
            qps = total_queries / total_time
        else:
            qps = 0

        # Write final results
        rf.write(f"\nTotal Queries: {total_queries}\n")
        rf.write(f"Total Time: {total_time:.6f} seconds\n")
        rf.write(f"Average Latency: {total_latency / total_queries:.6f} seconds\n")
        rf.write(f"QPS: {qps:.6f} queries per second\n")
        
        print(f"\nTotal Queries: {total_queries}")
        print(f"Total Time: {total_time:.6f} seconds")
        print(f"Average Latency: {total_latency / total_queries:.6f} seconds")
        print(f"QPS: {qps:.6f} queries per second")

test_get_proof_performance(leaf_address_file, test_result_file)