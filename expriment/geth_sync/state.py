import json
import random
from collections import OrderedDict
from web3 import Web3

# Path to your IPC file
ipc_path = '/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb/geth.ipc'
# ipc_path = '/media/cxa/4T_ETH/eth/eth_hash_4m_pebbeldb/geth.ipc'
timeout = 60

# Connect to the IPC interface
w3 = Web3(Web3.IPCProvider(ipc_path, timeout=timeout))
if w3.isConnected():
    print("Connected to Geth via IPC")

syncing = w3.eth.syncing
if syncing:
    print("Node is syncing...")

# block = w3.eth.get_block('latest')
# print("latest block: ",block['number'], block['stateRoot'].hex())
latest_block_number = w3.eth.get_block_number()
print("latest block number: ", latest_block_number)

addr = "0x1DCb8d1F0FCc8CbC8C2d76528E877F915e299fbE"
blk = 225045
balance = w3.eth.get_balance(addr, blk)
print("balance: ", balance)
proof = w3.eth.get_proof(addr, [], blk)
print("proof: ", proof)