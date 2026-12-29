#!/bin/bash

# 常量定义
SRC_FILE="./kit-list-ips"
DEST_DIR="/usr/local/bin/"

IPS=("h1.4" "h1.13" "h1.23" "h1.11" "aliyun" "h50.11" "h50.12" "h50.13" "txy" "syxx-app" "syxx-db")
MAX_JOBS=5

GREEN='\033[32m'
NC='\033[0m'

for ip in "${IPS[@]}"; do
    while (( $(jobs -r | wc -l) >= MAX_JOBS )); do
        sleep 0.5
    done
    scp -r "$SRC_FILE" "$ip:$DEST_DIR/" &
	# {
	# 	echo "正在传输到服务器: $ip"
	# 	scp -r "$SRC_FILE" "$ip:$DEST_DIR/"
	# } &
done

wait
echo -e "${GREEN}所有传输完成。${NC}"