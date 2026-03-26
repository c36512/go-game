#!/bin/bash

# 1. 定义路径
PROTO_DIR="./protocol/proto"
OUT_DIR="./protocol/pb"

# 2. 确保输出根目录存在
if [ ! -d "$OUT_DIR" ]; then
    mkdir -p "$OUT_DIR"
fi

echo "Starting proto generation..."

# 3. 核心命令
# -I 或 --proto_path: 指定搜索 import 的根目录
# --go_out: 指定输出根目录
# --go_opt=paths=source_relative: 关键！
#    它会让生成的 .go 文件路径与输入文件的【相对路径】完全一致
#    例如：$PROTO_DIR/login/req.proto -> $OUT_DIR/login/req.pb.go

protoc --proto_path=$PROTO_DIR \
       --go_out=$OUT_DIR \
       --go_opt=paths=source_relative \
  --go-grpc_out=$OUT_DIR \
       $(find $PROTO_DIR -maxdepth 1 -name "*.proto")

# 检查执行结果
if [ $? -eq 0 ]; then
    echo "---------------------------------------"
    echo "SUCCESS: All proto files generated to $OUT_DIR"
    echo "---------------------------------------"
else
    echo "---------------------------------------"
    echo "FAILED: Some errors occurred during generation"
    echo "---------------------------------------"
fi
