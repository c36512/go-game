#!/usr/bin/env bash
set -e

cd server/main_server/src/server
go build -o main_server

echo "build success: server/main_server/src/server/main_server"
