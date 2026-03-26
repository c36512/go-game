#!/bin/bash

docker load -i niuniu-server.tar

docker run -d --name niuniu-server -p 6060:6060 -p 8666:8666 \
	-v ./config.yaml:/app/config.yaml niuniu-server:latest
