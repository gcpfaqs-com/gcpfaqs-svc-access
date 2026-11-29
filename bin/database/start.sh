#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

docker compose -f docker-compose.dev.yaml up -d
 