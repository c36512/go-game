#!/bin/bash

docker build -t niuniu-server:latest -f gateway/Dockerfile .

docker save -o niuniu-server.tar niuniu-server:latest
