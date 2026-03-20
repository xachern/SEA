str1 = 'INFO [05-22|15:17:08.849] getReqCount                              database=/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/chaindata count=5\n'
str2 = 'INFO [05-22|15:17:08.849] getReqReadBytes                          database=/media/cxa/4T_ETH/eth/eth_test2_hash_leveldb_2.4m_backup/geth/chaindata bytes=3,122,328\n' 

# 找到包含 count= 的部分
count_part = [part for part in str1.split() if part.startswith('count=')][0]
getReqCountStr = count_part.split('=')[1].replace(',', '')
getReqCount = int(getReqCountStr)

# 找到包含 bytes= 的部分
bytes_part = [part for part in str2.split() if part.startswith('bytes=')][0]
getReqReadBytesStr = bytes_part.split('=')[1].replace(',', '')
getReqReadBytes = int(getReqReadBytesStr)

print(f"getReqCount: {getReqCount}")
print(f"getReqReadBytes: {getReqReadBytes}")
