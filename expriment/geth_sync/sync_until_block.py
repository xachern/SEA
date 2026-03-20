import json
import random
from collections import OrderedDict
from web3 import Web3
import os
import signal
import subprocess
import time

stop_block_number = 8000000

geth_bin_path = "/home/cxa/code/geth/chainkv/geth-1.14.0/build/bin/geth"
# base_dir = "/media/cxa/4T_ETH/eth/chainkv_4m_leveldb"
base_dir = "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb"



# 定义 geth 启动命令
# geth_command = [
#     "/home/cxa/code/geth/geth-1.13.14/geth",
#     "--datadir", base_dir,
#     "--state.scheme", "hash",
#     "--syncmode", "full",
#     "--gcmode", "archive",
#     "--db.engine", "leveldb",
#     "--snapshot=false",  # 禁用快照模式
#     "--history.state", "0",
#     "--history.transactions", "0",
#     "--authrpc.jwtsecret", "/home/cxa/code/geth/prysm/jwt.hex",
#     "--authrpc.addr", "localhost",
#     "--authrpc.port", "8551",
#     "--cache", "32768",
#     "--log.file", base_dir+ "/geth.log"
# ]

geth_command = [
    geth_bin_path,
    "--datadir", base_dir,
    "--state.scheme", "hash",
    "--syncmode", "full",
    "--gcmode", "archive",
    "--db.engine", "leveldb",
    "--snapshot=false",  # 禁用快照模式
    "--history.state", "0",
    "--history.transactions", "0",
    "--authrpc.jwtsecret", "/home/cxa/code/geth/prysm/jwt.hex",
    "--authrpc.addr", "localhost",
    "--authrpc.port", "8551",
    "--cache", "8192",
    "--log.file", base_dir+ "/geth.log"
]

# 启动 geth 进程
# geth_process = subprocess.Popen(geth_command)
with open(base_dir+"/geth_stdout.log", "w") as stdout_file, \
     open(base_dir+"/geth_stderr.log", "w") as stderr_file:
    try:
        geth_process = subprocess.Popen(geth_command, stdout=stdout_file, stderr=stderr_file)
    except Exception as e:
        print(f"Failed to start geth: {e}")
        exit(1)

# 获取 geth 的 PID
geth_pid = geth_process.pid
print(f"geth started with PID: {geth_pid}")


time.sleep(60)


# Path to your IPC file
ipc_path = base_dir + '/geth.ipc'
print(f"IPC file path: {ipc_path}")

# wait for ipc file to be created
max_wait_time = 3600*3  # 最大等待时间, 3 hours
start_time = time.time()

# 检查 IPC 文件是否已创建
while not os.path.exists(ipc_path):
    if time.time() - start_time > max_wait_time:
        print("Timeout: IPC file was not created within the expected time.")
        exit(1)
    print(int((time.time() - start_time)/60)," minutes, Waiting for IPC file to be created...")
    time.sleep(10)  # 每 10 秒检查一次


time.sleep(120)

# Connect to the IPC interface
timeout = 60
w3 = Web3(Web3.IPCProvider(ipc_path, timeout=timeout))
if w3.isConnected():
    print("Connected to Geth via IPC")
else:
    print("Failed to connect to Geth via IPC")
    exit(1)

def check_block_number():
    while True:
        # 获取最新区块号
        # block = w3.eth.get_block('latest')
        # latest_block_number = block['number']
        latest_block_number = w3.eth.get_block_number()

        if latest_block_number < stop_block_number:
            print("Latest block number:", latest_block_number)
        else:
            print("Achieve block number:", latest_block_number)

            # 发送 SIGINT 信号
            os.kill(geth_pid, signal.SIGINT)
            print("Sent SIGINT signal to geth process")

            # 等待 geth 进程结束
            exit_code = geth_process.wait()
            if exit_code == 0:
                print("geth process exited successfully")
            else:
                print(f"geth process exited with code: {exit_code}")
            break

        # 每隔 10 秒检查一次
        time.sleep(60)

# 启动定时检查
check_block_number()
print("finish")

