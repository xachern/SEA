#!/bin/bash
# 监控 CPU 和内存使用率
LOG_FILE="./stat_mem.log"
echo "Memory Usage:" > $LOG_FILE

# 捕获 Ctrl+C 信号并退出
trap "echo 'Script terminated by user.'; exit" SIGINT

free | head -n 2 >> $LOG_FILE
while true; do
    free | grep -i "mem" >> $LOG_FILE
    sleep 1 # 1s
done