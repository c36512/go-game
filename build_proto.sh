#!/bin/bash

# ========================================
# 批量生成 pb.go 脚本
# ========================================

# 当前目录为 proto 文件所在目录
cd ./protocol/proto/main_server
# 当前目录为 proto 文件所在目录
PROTO_DIR=$(pwd)
OUT_DIR="../../../server/main_server/src/server/msg"

mkdir -p "$OUT_DIR"

echo "---------------------------------------"
echo "Proto generation start..."
echo "---------------------------------------"

for proto_file in "$PROTO_DIR"/*.proto; do
    if [ -f "$proto_file" ]; then
        file_name="${proto_file##*/}"   # 用 bash 内置方式取文件名
        protoc -I="$PROTO_DIR" \
               --go_out="$OUT_DIR" \
               --go_opt=paths=source_relative \
               --go_opt=M$(basename "$proto_file")=./msg \
               "$proto_file"

        if [ $? -ne 0 ]; then
            echo "FAILED to generate $file_name"
        else
            echo "SUCCESS: $file_name"
        fi
        echo "---------------------------------------"
    fi
done

echo "All proto files processed."