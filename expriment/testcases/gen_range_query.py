import json
import random
import clickhouse_connect
import os

# CREATE TABLE test1.addr_degree
# (
#     `Addr` FixedString(20) CODEC(ZSTD),
#     `Degree` UInt64 CODEC(ZSTD),
#     `Indegree` UInt64 CODEC(ZSTD),
#     `Outdegree` UInt64 CODEC(ZSTD)
# )
# ENGINE = MergeTree
# ORDER BY Addr
# SETTINGS index_granularity = 8192;

#    ┌─degree_range─┬─count─┐
# 1. │ [1,5]        │ 40735 │
# 2. │ [6,10]       │  5001 │
# 3. │ [11,100]     │  6658 │
# 4. │ [101,1000]   │  2695 │
# 5. │ [1k,10k]     │   251 │
# 6. │ [10k,100k]   │    27 │
# 7. │ [100k,1m]    │     3 │
#    └──────────────┴───────┘

# only accounts created before this block number
end_block = 800000

# 查询限制
one_hotness_query_limit = 100

# 初始化集合
hot_account_set = set()  # 热账户：Degree > 100
medium_account_set = set()  # 中等账户：10 < Degree <= 100
cold_account_set = set()  # 冷账户：Degree <= 10

# 输出目录
output_dir = f'./range_query_end_{end_block}_cnt_{one_hotness_query_limit}'
os.makedirs(output_dir, exist_ok=True)

# 输出文件
hot_account_file = os.path.join(output_dir, 'hot_account.txt')
medium_account_file = os.path.join(output_dir, 'medium_account.txt')
cold_account_file = os.path.join(output_dir, 'cold_account.txt')

# ClickHouse 客户端
client = clickhouse_connect.get_client(host='localhost')

# 查询热账户（Degree > 100）
hot_sql = f"""
    SELECT hex(Addr)
    FROM test1.addr_degree
    WHERE Degree > 100
    ORDER BY rand()
    LIMIT {one_hotness_query_limit}
"""
hot_result = client.query(hot_sql)
hot_account_set = {row[0] for row in hot_result.result_rows}

# 查询中等账户（10 < Degree <= 100）
medium_sql = f"""
    SELECT hex(Addr)
    FROM test1.addr_degree
    WHERE Degree > 10 AND Degree <= 100
    ORDER BY rand()
    LIMIT {one_hotness_query_limit}
"""
medium_result = client.query(medium_sql)
medium_account_set = {row[0] for row in medium_result.result_rows}

# 查询冷账户（Degree <= 10）
cold_sql = f"""
    SELECT hex(Addr)
    FROM test1.addr_degree
    WHERE Degree <= 10
    ORDER BY rand()
    LIMIT {one_hotness_query_limit}
"""
cold_result = client.query(cold_sql)
cold_account_set = {row[0] for row in cold_result.result_rows}

# 将结果写入文件
with open(hot_account_file, "w") as f:
    for addr in hot_account_set:
        f.write(f"{addr}\n")

with open(medium_account_file, "w") as f:
    for addr in medium_account_set:
        f.write(f"{addr}\n")

with open(cold_account_file, "w") as f:
    for addr in cold_account_set:
        f.write(f"{addr}\n")

print(f"Data saved to {output_dir}")
print(f"Hot accounts: {len(hot_account_set)}")
print(f"Medium accounts: {len(medium_account_set)}")
print(f"Cold accounts: {len(cold_account_set)}")