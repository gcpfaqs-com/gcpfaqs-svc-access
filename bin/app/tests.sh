#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

go test -count=1 ./...
