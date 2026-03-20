import os
import os
import signal
import subprocess
import time
import pandas as pd
from file_read_backwards import FileReadBackwards

startBlock = 500000
endBlock = 2000000
blockInterval = 100000


geth_command = [
    "/home/cxa/code/geth/go-ethereum-1.13.14/build/bin/geth",
    "--datadir", "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup",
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
    "--cache", "64", # disable cache
    "--metrics",
    "--maxpeers", "0",
    "--http",
    "--http.addr", "127.0.0.1",
    "--http.port", "8545",
    "--http.api", "eth,net,web3,debug",
    "--metrics",
    "--metrics.addr", "127.0.0.1",
    "--metrics.port", "6060",
    "--log.file", "/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth.log"
]


results = []  # 用于存储所有结果的列表
for i in range(startBlock, endBlock, blockInterval):
    print(f"Processing block {i}")
    
    # start the server process, get the pid, then kill it
    # 启动 geth 进程
    with open("./geth_stdout.log", "w") as stdout_file, \
        open("./geth_stderr.log", "w") as stderr_file:
        try:
            geth_process = subprocess.Popen(geth_command, stdout=stdout_file, stderr=stderr_file)
        except Exception as e:
            print(f"Failed to start geth: {e}")
            exit(1)
    geth_pid = geth_process.pid
    # print(f"geth started with PID: {geth_pid}")

    # wait for 2 seconds
    time.sleep(4)

    # start the client process
    # home/cxa/code/geth/state_trie_traversal/src/main {i}
    client_cmd = [
        "/home/cxa/code/geth/state_trie_traversal/src/main",
        str(i)
    ]
    with open("./client_stdout.log", "w") as stdout_file, \
        open("./client_stderr.log", "w") as stderr_file:
        try:
            client_process = subprocess.Popen(client_cmd, stdout=stdout_file, stderr=stderr_file)
        except Exception as e:
            print(f"Failed to start client: {e}")
            exit(1)

    # 获取客户端 PID
    client_pid = client_process.pid
    # print(f"Client started with PID: {client_pid}")

    # 等待客户端进程结束
    os.waitpid(client_pid, 0)
    
    
    # 发送 SIGINT 信号
    os.kill(geth_pid, signal.SIGINT)
    # print("Sent SIGINT signal to geth process")

    # 等待 geth 进程结束
    exit_code = geth_process.wait()
    # if exit_code == 0:
    #     print("geth process exited successfully")
    # else:
    #     print(f"geth process exited with code: {exit_code}")

    # sleep for 2 seconds
    time.sleep(2)

    # read last 2 line of geth_stderr.log
    # ['INFO [05-22|15:17:08.849] getReqCount                              database=/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/chaindata count=5\n', 
    # 'INFO [05-22|15:17:08.849] getReqReadBytes                          database=/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/chaindata bytes=3,122,328\n']
    with FileReadBackwards('/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth.log') as file:
        lineNum = 0
        getReqReadBytesLine = None
        getReqCountLine = None
        for line in file:
            lineNum += 1
            # if contains getReqReadBytes
            if "getReqReadBytes" in line:
                getReqReadBytesLine = line
                continue
            if getReqReadBytesLine and "getReqCount" in line:
                getReqCountLine = line
                break
            if lineNum > 10:
                break
        # 找到包含 count= 的部分
        count_part = [part for part in getReqCountLine.split() if part.startswith('count=')][0]
        getReqCountStr = count_part.split('=')[1].replace(',', '')
        getReqCount = int(getReqCountStr)
        # 找到包含 bytes= 的部分
        bytes_part = [part for part in getReqReadBytesLine.split() if part.startswith('bytes=')][0]
        getReqReadBytesStr = bytes_part.split('=')[1].replace(',', '')
        getReqReadBytes = int(getReqReadBytesStr)
        print(f"getReqCount: {getReqCount}, getReqReadBytes: {getReqReadBytes}")

        # append to results
        results.append({
            "blockNum": i,
            "getReqCount": getReqCount,
            "getReqReadBytes": getReqReadBytes
        })
        
    # exit(0)

# 保存到 CSV
result_df = pd.DataFrame(results)
result_df.to_csv("result.csv", index=False)