import json
import random
import clickhouse_connect
import os

# ancient query: before 0.8m blocks
ancient_blk_limit = 800000
# recent query: after 1.2m blocks, same address
recent_blk_limit = 1200000
end_block = 1370000

total_query_limit = 100
ancient_query = dict() # address -> block number
recent_query = dict() # address -> block number
account_set = set()
failed_account_set = set() # avoid check failed account again

# Output file
output_dir = f'./point_query_ancient_{ancient_blk_limit}_recent_{recent_blk_limit}_end_{end_block}_cnt_{total_query_limit}'
os.makedirs(output_dir, exist_ok=True)
recent_query_file = os.path.join(output_dir, 'recent_query.txt')
ancient_query_file = os.path.join(output_dir, 'ancient_query.txt')


# sql_limit_number = 1000
sql_limit_number = total_query_limit
client = clickhouse_connect.get_client(host='localhost')

while len(ancient_query) < total_query_limit:
    # ORDER BY rand(), 每次 limit 抽样的的结果顺序不同
    ancient_account_sql = f"""
        SELECT BlockNumber, hex(`FromAddr`), hex(`ToAddr`) 
        FROM test1.txn 
        WHERE BlockNumber < {ancient_blk_limit}
        ORDER BY rand()
        LIMIT {sql_limit_number}
    """
    result = client.query(ancient_account_sql)
    rows = result.result_rows


    for row in rows:
        blknum = row[0]
        from_addr = row[1]
        to_addr = row[2]
        if from_addr not in failed_account_set and from_addr not in account_set:
            # try to fetch a recent block number
            recent_account_sql = f"""
                SELECT BlockNumber
                FROM test1.txn
                WHERE ( `FromAddr` = unhex('{from_addr}') OR `ToAddr` = unhex('{from_addr}') )
                    AND BlockNumber >= {recent_blk_limit} AND BlockNumber < {end_block}
                LIMIT 1
            """
            result = client.query(recent_account_sql)
            recent_rows = result.result_rows
            if len(recent_rows) == 0:
                failed_account_set.add(from_addr)
                continue
            
            recent_query[from_addr] = recent_rows[0][0]
            ancient_query[from_addr] = blknum
            account_set.add(from_addr)
        if to_addr not in failed_account_set and to_addr not in account_set:
            # try to fetch a recent block number
            recent_account_sql = f"""
                SELECT BlockNumber
                FROM test1.txn
                WHERE ( `FromAddr` = unhex('{to_addr}') OR `ToAddr` = unhex('{to_addr}') )
                    AND BlockNumber >= {recent_blk_limit} AND BlockNumber < {end_block}
                LIMIT 1
            """
            result = client.query(recent_account_sql)
            recent_rows = result.result_rows
            if len(recent_rows) == 0:
                failed_account_set.add(to_addr)
                continue

            recent_query[to_addr] = recent_rows[0][0]
            ancient_query[to_addr] = blknum
            account_set.add(to_addr)

    print("ancient query ",len(ancient_query), " recent query ", len(recent_query))

# if more than limit, randomly select
if len(ancient_query) > total_query_limit:
    ancient_query = dict(random.sample(ancient_query.items(), total_query_limit))
if len(recent_query) > total_query_limit:
    recent_query = dict(random.sample(recent_query.items(), total_query_limit))

# Write to file
with open(recent_query_file, "w") as f:
    for addr, blknum in recent_query.items():
        f.write(f"{addr},{blknum}\n")
with open(ancient_query_file, "w") as f:
    for addr, blknum in ancient_query.items():
        f.write(f"{addr},{blknum}\n")

print("Data saved to", output_dir)