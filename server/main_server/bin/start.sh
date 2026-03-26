#!/bin/bash

# ==========================
# Go 程序启动脚本
# ==========================

set -e

# 可执行文件路径
APP_BIN="./app"

# 配置文件
CONF_FILE="./conf/agent.json"

# 日志目录
LOG_DIR="./logs"
mkdir -p "$LOG_DIR"

# 日志文件
LOG_FILE="$LOG_DIR/app.log"

# PID 文件
PID_FILE="$LOG_DIR/app.pid"

# 检查是否已有进程在运行
if [ -f "$PID_FILE" ]; then
    if kill -0 $(cat "$PID_FILE") 2>/dev/null; then
        echo "程序已经在运行，PID=$(cat $PID_FILE)"
        exit 1
    else
        echo "旧的 PID 文件存在，删除它"
        rm -f "$PID_FILE"
    fi
fi

echo "启动程序..."
echo "配置文件: $CONF_FILE"
echo "日志文件: $LOG_FILE"

# 后台启动
nohup "$APP_BIN" -agent-conf="$CONF_FILE" > "$LOG_FILE" 2>&1 &

# 保存 PID
echo $! > "$PID_FILE"

echo "程序已启动，PID=$(cat $PID_FILE)"
