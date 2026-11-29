#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

SERVER_ADDRESS=":8082" \
DATABASE_DSN="host=localhost port=5433 user=postgres password=postgres dbname=gcpfaqs-svc-accesss_test sslmode=disable" \
go run cmd/rest/main.go

 