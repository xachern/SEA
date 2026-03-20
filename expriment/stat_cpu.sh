#!/bin/bash
# 监控 CPU 和内存使用率
LOG_FILE="./stat_cpu.log"
echo "CPU Usage:" > $LOG_FILE

# 捕获 Ctrl+C 信号并退出
trap "echo 'Script terminated by user.'; exit" SIGINT

# mpstat 1 3 >> $LOG_FILE
# echo "" >> $LOG_FILE
while true; do
    # mpstat 1 1 | grep -i "average"
    # mpstat 1 3 | tail -n 4 | head -n 3 >> $LOG_FILE # take 3 snapshots, each 1s apart
    mpstat 1 >> $LOG_FILE # take 3 snapshots, each 1s apart
done