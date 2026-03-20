
# input : "0x1c89fbf5750ea4a2cdd8615de1e173836fe937b8"
# output: remove "" 

input_file = "./contract_blk_5w_cnt_1k.csv"
output_file = "contract_blk_5w_cnt_1k.txt"

with open(input_file, "r") as f:
    lines = f.readlines()
    with open(output_file, "w") as f2:
        for line in lines:
            line = line.strip()
            # remove ""
            line = line[1:-1]
            f2.write(line)
            f2.write("\n")