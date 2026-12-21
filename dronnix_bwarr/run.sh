#!/bin/bash

set -e
cd $(dirname "${BASH_SOURCE[0]}")

echo
printf "\e[0;32mdronnix/bwarr\e[0m (Go, bwarr.BWArr)\n"
go run main.go
